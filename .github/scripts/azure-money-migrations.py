"""Run the existing money migrator as a protected, pre-provisioned manual job."""
import importlib.util
import json
import os
from pathlib import Path
import re
import sys
import time

spec = importlib.util.spec_from_file_location("backend", Path(__file__).with_name("azure-backend-staging.py"))
backend = importlib.util.module_from_spec(spec)
spec.loader.exec_module(backend)
shared = backend.shared
JOB = "nantty-stg-money-migrations"


def configuration(raw, group, subscription):
    targets = shared.configuration(raw)
    if set(targets) != {"go-money"}:
        raise ValueError("Only the go-money image is permitted")
    if not re.fullmatch(r"[A-Za-z0-9_.()-]{1,90}", group):
        raise ValueError("Invalid resource group")
    if not re.fullmatch(r"[0-9a-fA-F]{8}-(?:[0-9a-fA-F]{4}-){3}[0-9a-fA-F]{12}", subscription):
        raise ValueError("Invalid subscription")
    return targets["go-money"]


def check_job(job, group, subscription, location):
    expected = f"/subscriptions/{subscription}/resourceGroups/{group}/providers/Microsoft.App/jobs/{JOB}"
    if (job.get("id", "").lower() != expected.lower()
            or (job.get("location") or "").lower().replace(" ", "") != location
            or (job.get("tags") or {}).get("environment") != "staging"):
        raise ValueError("Job must be the explicitly tagged staging job in the approved region")
    props = job.get("properties") or {}
    config = props.get("configuration") or {}
    manual = config.get("manualTriggerConfig") or {}
    containers = (props.get("template") or {}).get("containers") or []
    if (config.get("triggerType") != "Manual" or config.get("replicaRetryLimit") != 0
            or manual.get("parallelism") != 1 or manual.get("replicaCompletionCount") != 1
            or len(containers) != 1):
        raise ValueError("Job must be manual, single-replica and have no automatic retries")
    container = containers[0]
    env = [item for item in container.get("env", []) if item.get("name") == "MONEY_MIGRATION_DATABASE_URL"]
    if (container.get("command") not in (None, [], ["/app"])
            or container.get("args") != ["--migrate-money"]
            or len(env) != 1 or not env[0].get("secretRef") or env[0].get("value")):
        raise ValueError("Job must use the money migrator and a secret reference")


def status(execution):
    return (execution.get("properties") or {}).get("status") or execution.get("status")


def run(target, group, subscription, location, sleep=time.sleep):
    common = ["--name", JOB, "--resource-group", group, "--subscription", subscription]
    check_job(shared.az("containerapp", "job", "show", *common), group, subscription, location)
    executions = shared.az("containerapp", "job", "execution", "list", *common)
    if not isinstance(executions, list) or any(status(e) not in ("Succeeded", "Failed", "Stopped") for e in executions):
        raise ValueError("An execution is active or its status is unknown; inspect it before retrying")
    started = shared.az("containerapp", "job", "start", *common, "--image", target["image"],
                        "--command", "/app", "--args=--migrate-money")
    name = (started or {}).get("name", "")
    if not re.fullmatch(r"[a-z0-9][a-z0-9-]{1,100}", name):
        raise ValueError("Could not identify started execution; inspect the job before retrying")
    print("Started money migration execution " + name, flush=True)
    for _ in range(120):
        execution = shared.az("containerapp", "job", "execution", "show", *common, "--job-execution-name", name)
        containers = ((execution.get("properties") or {}).get("template") or {}).get("containers") or []
        if (len(containers) != 1 or containers[0].get("image") != target["image"]
                or containers[0].get("command") != ["/app"] or containers[0].get("args") != ["--migrate-money"]):
            raise ValueError("Execution template does not match the approved migrator; inspect before retrying")
        state = status(execution)
        if state == "Succeeded":
            return {"source_sha": target["source_sha"], "image": target["image"],
                    "subscription": subscription.lower(), "resource_group": group.lower(),
                    "location": location, "job": JOB, "execution": name}
        if state in ("Failed", "Stopped"):
            raise ValueError("Migration did not succeed; inspect execution " + name)
        sleep(5)
    raise ValueError("Migration still pending; inspect execution " + name + " before retrying")


def main():
    group, subscription = os.environ["RESOURCE_GROUP"], os.environ["SUBSCRIPTION_ID"]
    location = os.environ["AZURE_LOCATION"].lower()
    if not re.fullmatch(r"[a-z][a-z0-9]{2,40}", location):
        raise ValueError("An explicit Azure region is required")
    target = configuration(os.environ["MONEY_MIGRATION_TARGET"], group, subscription)
    if sys.argv[1] == "validate":
        print("Validated staging money migration target")
    elif sys.argv[1] == "execute":
        if (os.environ.get("PAID_AUTHORIZATION") != "authorize-paid-staging"
                or os.environ.get("MIGRATION_AUTHORIZATION") != "migrate-staging-money"):
            raise ValueError("Explicit staging migration authorization required")
        backend.verify_images({"go-money": target})
        receipt = run(target, group, subscription, location)
        Path("money-migration-receipt.json").write_text(json.dumps(receipt, sort_keys=True))
    else:
        raise ValueError("Unknown operation")


if __name__ == "__main__":
    main()
