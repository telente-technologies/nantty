import importlib.util
import json
import os
from pathlib import Path
import re
import subprocess
import sys
import tempfile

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
            changes.append((common, previous))
            shared.az("containerapp", "update", *common, "--image", target["image"],
                      "--revision-suffix", suffix)
            verify_revision(common, revision, target["image"])
            shared.az("containerapp", "ingress", "traffic", "set", *common,
                      "--revision-weight", revision + "=100")
            verify_traffic(common, revision)
    except Exception:
        failures = []
        for common, previous in reversed(changes):
            try:
                shared.az("containerapp", "ingress", "traffic", "set", *common,
                          "--revision-weight", previous + "=100")
                shared.wait_revision(common, previous)
                verify_traffic(common, previous)
            except Exception:
                failures.append(previous)
        if failures:
            print("Rollback verification failed for: " + ", ".join(failures), file=sys.stderr)
        raise


def main():
    targets = shared.configuration(os.environ["BACKEND_TARGETS"])
    operation = sys.argv[1]
    if operation == "validate":
        print("Validated backend targets: " + ", ".join(sorted(targets)))
    elif operation == "verify-images":
        verify_images(targets)
    elif operation == "deploy":
        if (os.environ.get("PAID_AUTHORIZATION") != "authorize-paid-staging"
                or os.environ.get("SCHEMA_AUTHORIZATION") != "schema-compatible"):
            raise ValueError("Explicit staging and schema compatibility authorization required")
        deploy(targets, os.environ["RESOURCE_GROUP"], os.environ["SUBSCRIPTION_ID"],
               os.environ["REVISION_SUFFIX"])
    else:
        raise ValueError("Unknown operation")


if __name__ == "__main__":
    main()
