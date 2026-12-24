import importlib.util
import json
import os
from pathlib import Path
import re
import subprocess
import sys
import tempfile
import time
import urllib.request

ROOT = Path(__file__).resolve().parents[2]
spec = importlib.util.spec_from_file_location("azure_staging", Path(__file__).with_name("azure-web-staging.py"))
shared = importlib.util.module_from_spec(spec)
spec.loader.exec_module(shared)
SERVICES = json.loads((ROOT / "infra/azure/backend-staging/services.json").read_text())
shared.APPS = set(SERVICES)
shared.SPECS = SERVICES
shared.PUBLISH_WORKFLOW = ".github/workflows/azure-backend-images.yml"


def verify_images(targets):
    for service, target in targets.items():
        image = target["image"]
        package = f"ghcr.io/telente-technologies/nantty-{service}"
        if not re.fullmatch(re.escape(package) + r"@sha256:[0-9a-f]{64}", image):
            raise ValueError("Image must match the backend package and SHA256 digest")
        run_id = target["publish_run_id"]
        run = json.loads(subprocess.check_output(
            ["gh", "api", f"repos/{shared.REPOSITORY}/actions/runs/{run_id}"], text=True))
        with tempfile.TemporaryDirectory() as directory:
            subprocess.run(["gh", "run", "download", str(run_id), "-R", shared.REPOSITORY,
                            "-n", f"backend-provenance-{service}", "-D", directory],
                           check=True, stdout=subprocess.DEVNULL)
            manifest = json.loads((Path(directory) / "backend-provenance.json").read_text())
        shared.validate_provenance(service, target, run, manifest)
        subprocess.run(["docker", "manifest", "inspect", image], check=True, stdout=subprocess.DEVNULL)


def migration_run_id(targets):
    value = os.environ.get("MONEY_MIGRATION_RUN_ID", "")
    if "go-money" in targets and not re.fullmatch(r"[1-9][0-9]*", value):
        raise ValueError("A successful protected money migration run is required")
    return value


def validate_money_receipt(target, run, receipt, run_id, group, subscription, location):
    if (run.get("id") != int(run_id) or run.get("event") != "workflow_dispatch"
            or run.get("head_branch") != "main" or run.get("status") != "completed"
            or run.get("conclusion") != "success"
            or (run.get("repository") or {}).get("full_name") != shared.REPOSITORY
            or (run.get("head_repository") or {}).get("full_name") != shared.REPOSITORY
            or (run.get("path") or "").split("@", 1)[0] != ".github/workflows/azure-money-migrations.yml"):
        raise ValueError("Migration must come from the successful protected main workflow")
    expected = {"source_sha": target["source_sha"], "image": target["image"],
                "resource_group": group.lower(), "subscription": subscription.lower(),
                "location": location.lower(), "job": "nantty-stg-money-migrations"}
    if (set(receipt) != set(expected) | {"execution"}
            or any(receipt.get(key) != value for key, value in expected.items())
            or not re.fullmatch(r"[a-z0-9][a-z0-9-]{1,100}", receipt.get("execution", ""))):
        raise ValueError("Migration receipt does not match the deployed money image and environment")


def verify_money_migration(targets):
    run_id = migration_run_id(targets)
    if "go-money" not in targets:
        return
    run = json.loads(subprocess.check_output(
        ["gh", "api", f"repos/{shared.REPOSITORY}/actions/runs/{run_id}"], text=True))
    with tempfile.TemporaryDirectory() as directory:
        subprocess.run(["gh", "run", "download", run_id, "-R", shared.REPOSITORY,
                        "-n", "money-migration-receipt", "-D", directory],
                       check=True, stdout=subprocess.DEVNULL)
        receipt = json.loads((Path(directory) / "money-migration-receipt.json").read_text())
    validate_money_receipt(targets["go-money"], run, receipt, run_id,
                           os.environ["RESOURCE_GROUP"], os.environ["SUBSCRIPTION_ID"],
                           os.environ["AZURE_LOCATION"])


def verify_revision(common, revision, expected_image):
    shared.wait_revision(common, revision)
    result = shared.az("containerapp", "revision", "show", *common, "--revision", revision)
    containers = result["properties"]["template"]["containers"]
    if len(containers) != 1 or containers[0]["image"] != expected_image:
        raise ValueError("Azure revision image does not match the approved digest")


def verify_traffic(common, revision):
    result = shared.az("containerapp", "show", *common)
    traffic = result["properties"]["configuration"]["ingress"]["traffic"]
    if (len(traffic) != 1 or traffic[0].get("weight") != 100
            or traffic[0].get("revisionName") != revision or traffic[0].get("latestRevision")):
        raise ValueError("Azure ingress traffic does not match the expected revision")


def healthy(url):
    class NoRedirect(urllib.request.HTTPRedirectHandler):
        def redirect_request(self, *args, **kwargs):
            return None

    opener = urllib.request.build_opener(NoRedirect)
    for attempt in range(30):
        try:
            request = urllib.request.Request(url + "?probe=" + str(time.time_ns()),
                                             headers={"Cache-Control": "no-cache"})
            with opener.open(request, timeout=5) as response:
                if response.status == 200:
                    return
        except (OSError, ValueError):
            pass
        if attempt < 29:
            time.sleep(10)
    raise RuntimeError("Backend readiness endpoint did not return HTTP 200")


def deploy(targets, group, subscription, suffix):
    if (not re.fullmatch(r"[0-9a-fA-F]{8}-(?:[0-9a-fA-F]{4}-){3}[0-9a-fA-F]{12}", subscription)
            or not re.fullmatch(r"[A-Za-z0-9_.()-]{1,90}", group)
            or not re.fullmatch(r"[a-z][a-z0-9-]{0,20}", suffix)):
        raise ValueError("Invalid subscription, resource group or revision suffix")
    plans = [shared.prepare_target(service, target, group, subscription, suffix)
             for service, target in sorted(targets.items())]
    changes = []
    try:
        for common, previous, revision, service, target in plans:
            changes.append((common, previous, target["health_url"]))
            shared.az("containerapp", "update", *common, "--image", target["image"],
                      "--revision-suffix", suffix)
            verify_revision(common, revision, target["image"])
            shared.az("containerapp", "ingress", "traffic", "set", *common,
                      "--revision-weight", revision + "=100")
            verify_traffic(common, revision)
            healthy(target["health_url"])
    except Exception:
        failures = []
        for common, previous, url in reversed(changes):
            try:
                shared.az("containerapp", "ingress", "traffic", "set", *common,
                          "--revision-weight", previous + "=100")
                shared.wait_revision(common, previous)
                verify_traffic(common, previous)
                healthy(url)
            except Exception:
                failures.append(previous)
        if failures:
            print("Rollback verification failed for: " + ", ".join(failures), file=sys.stderr)
        raise


def main():
    targets = shared.configuration(os.environ["BACKEND_TARGETS"])
    operation = sys.argv[1]
    if operation == "validate":
        migration_run_id(targets)
        print("Validated backend targets: " + ", ".join(sorted(targets)))
    elif operation == "verify-images":
        verify_images(targets)
        verify_money_migration(targets)
    elif operation == "deploy":
        if (os.environ.get("PAID_AUTHORIZATION") != "authorize-paid-staging"
                or os.environ.get("SCHEMA_AUTHORIZATION") != "schema-compatible"):
            raise ValueError("Explicit staging and schema compatibility authorization required")
        verify_money_migration(targets)
        deploy(targets, os.environ["RESOURCE_GROUP"], os.environ["SUBSCRIPTION_ID"],
               os.environ["REVISION_SUFFIX"])
    else:
        raise ValueError("Unknown operation")


if __name__ == "__main__":
    main()
