"""Deploy digest-pinned frontend images to existing Container Apps only."""
import json
import os
from pathlib import Path
import re
import subprocess
import sys
import tempfile
import time
import urllib.parse
import urllib.request

TARGET_FILE = Path(__file__).resolve().parents[2] / "infra/azure/web-staging/targets.json"
SPECS = json.loads(TARGET_FILE.read_text())

APPS = {"admin", "ads", "developer", "sandbox", "seller", "studio", "web", "webapp"}
IMAGE = re.compile(r"[a-z0-9][a-z0-9.-]*(?::[0-9]+)?/[a-z0-9._/-]+@sha256:[0-9a-f]{64}")
NAME = re.compile(r"[a-z][a-z0-9-]{1,30}[a-z0-9]")


def configuration(raw):
    targets = json.loads(raw)
    if not isinstance(targets, dict) or not targets or not set(targets) <= APPS:
        raise ValueError("Expected a nonempty map of supported frontend apps")
    names = set()
    for app, target in targets.items():
        if set(target) != {"name", "image", "health_url", "publish_run_id", "source_sha"}:
            raise ValueError("Each target requires name, image, health_url, publish_run_id and source_sha")
        if not re.fullmatch(r"[0-9a-f]{40}", target["source_sha"]):
            raise ValueError("A full source SHA is required")
        if type(target["publish_run_id"]) is not int or target["publish_run_id"] <= 0:
            raise ValueError("A positive publishing workflow run ID is required")
        if not NAME.fullmatch(target["name"]) or target["name"] in names:
            raise ValueError("Invalid or duplicate Container App name")
        if target["name"] != SPECS[app]["name"]:
            raise ValueError("Container App name must match the staging target manifest")
        names.add(target["name"])
        if not IMAGE.fullmatch(target["image"]):
            raise ValueError("Image must be registry-qualified and pinned by SHA256")
        url = urllib.parse.urlsplit(target["health_url"])
        expected = SPECS[app]["health_path"]
        if (url.scheme != "https" or not url.hostname or url.username or url.password
                or url.path != expected or url.query or url.fragment or url.port):
            raise ValueError("Health URL must be an HTTPS origin with the app health path")
    return targets


def az(*args):
    result = subprocess.run(["az", *args, "--only-show-errors", "-o", "json"],
                            check=True, capture_output=True, text=True)
    return json.loads(result.stdout) if result.stdout.strip() else None


def healthy(url, app=None, source_sha=None):
    class NoRedirect(urllib.request.HTTPRedirectHandler):
        def redirect_request(self, *args, **kwargs):
            return None

    opener = urllib.request.build_opener(NoRedirect)
    for _ in range(30):
        try:
            request = urllib.request.Request(url + "?probe=" + str(time.time_ns()),
                                             headers={"Cache-Control": "no-cache"})
            with opener.open(request, timeout=5) as response:
                body = json.loads(response.read(4096))
                if (response.status == 200 and body.get("status") == "ok"
                        and (app is None or body.get("app") == app)
                        and (source_sha is None or body.get("source_sha") == source_sha)):
                    return
        except (OSError, ValueError):
            pass
        time.sleep(10)
    raise RuntimeError("Health check failed or returned a different build")


def prepare_target(app, target, group, subscription, suffix):
    name = target["name"]
    common = ["--subscription", subscription, "--resource-group", group, "--name", name]
    current = az("containerapp", "show", *common)
    expected_id = f"/subscriptions/{subscription}/resourceGroups/{group}/providers/Microsoft.App/containerApps/{name}"
    if (current.get("id") or "").casefold() != expected_id.casefold():
        raise ValueError("Container App resource ID does not match the approved subscription and group")
    props = current["properties"]["configuration"]
    if props["activeRevisionsMode"].lower() != "multiple":
        raise ValueError("Multiple revision mode is required")
    ingress = props["ingress"]
    host = urllib.parse.urlsplit(target["health_url"]).hostname
    hosts = {ingress.get("fqdn")} | {
        domain["name"] for domain in ingress.get("customDomains", [])}
    if host not in hosts or ingress.get("targetPort") != SPECS[app]["port"]:
        raise ValueError("Health host or ingress port does not match the target")
    containers = current["properties"]["template"]["containers"]
    if len(containers) != 1:
        raise ValueError("Exactly one application container is required")
    path = urllib.parse.urlsplit(target["health_url"]).path
    if not any(probe.get("type") == "Readiness" and
               probe.get("httpGet", {}).get("path") in {path, SPECS[app]["readiness_path"]} and
               probe.get("httpGet", {}).get("port") == SPECS[app]["port"]
               for probe in containers[0].get("probes", [])):
        raise ValueError("Matching HTTP readiness probe required")
    traffic = ingress["traffic"]
    if (len(traffic) != 1 or traffic[0].get("weight") != 100
            or traffic[0].get("latestRevision") or not traffic[0].get("revisionName")):
        raise ValueError("Traffic must be pinned to one existing revision")
    previous = traffic[0]["revisionName"]
    revision = name + "--" + suffix
    existing = az("containerapp", "revision", "list", *common)
    if any(item["name"] == revision for item in existing):
        raise ValueError("Revision already exists")
    return common, previous, revision, app, target


def wait_revision(common, revision):
    for _ in range(60):
        rev = az("containerapp", "revision", "show", *common, "--revision", revision)
        if rev["properties"].get("healthState") == "Healthy":
            return
        time.sleep(10)
    raise RuntimeError("Revision did not become healthy")



def verify_revision(common, revision, expected_image):
    wait_revision(common, revision)
    result = az("containerapp", "revision", "show", *common, "--revision", revision)
    containers = result["properties"]["template"]["containers"]
    if len(containers) != 1 or containers[0]["image"] != expected_image:
        raise ValueError("Azure revision image does not match the approved digest")


def verify_traffic(common, revision):
    result = az("containerapp", "show", *common)
    traffic = result["properties"]["configuration"]["ingress"]["traffic"]
    if (len(traffic) != 1 or traffic[0].get("weight") != 100
            or traffic[0].get("revisionName") != revision or traffic[0].get("latestRevision")):
        raise ValueError("Azure ingress traffic does not match the expected revision")


def deploy(targets, group, subscription, suffix):
    if (not re.fullmatch(r"[0-9a-fA-F]{8}-(?:[0-9a-fA-F]{4}-){3}[0-9a-fA-F]{12}", subscription)
            or not re.fullmatch(r"[A-Za-z0-9_.()-]{1,90}", group)
            or not re.fullmatch(r"[a-z][a-z0-9-]{0,20}", suffix)):
        raise ValueError("Invalid subscription, resource group or revision suffix")
    plans = [prepare_target(app, target, group, subscription, suffix)
             for app, target in sorted(targets.items())]
    changes = []
    try:
        for common, previous, revision, app, target in plans:
            # Record rollback before update so partial failures are covered.
            changes.append((common, previous, target["health_url"]))
            az("containerapp", "update", *common, "--image", target["image"],
               "--revision-suffix", suffix)
            verify_revision(common, revision, target["image"])
            az("containerapp", "ingress", "traffic", "set", *common,
               "--revision-weight", revision + "=100")
            verify_traffic(common, revision)
            healthy(target["health_url"], app, target["source_sha"])
    except Exception:
        failures = []
        for common, previous, url in reversed(changes):
            try:
                az("containerapp", "ingress", "traffic", "set", *common,
                   "--revision-weight", previous + "=100")
                wait_revision(common, previous)
                verify_traffic(common, previous)
            except Exception:
                failures.append(previous)
        if failures:
            print("Rollback verification failed for: " + ", ".join(failures), file=sys.stderr)
        raise


REPOSITORY = "telente-technologies/nantty"
PUBLISH_WORKFLOW = ".github/workflows/frontend-staging-publish.yml"


def validate_provenance(app, target, run, manifest):
    path = (run.get("path") or "").split("@", 1)[0]
    publication = ((run.get("event") == "workflow_dispatch" and path == PUBLISH_WORKFLOW)
                   or (run.get("event") in ("push", "workflow_dispatch") and path == ".github/workflows/azure-staging-release.yml"))
    if (run.get("id") != target["publish_run_id"] or not publication
            or run.get("head_branch") != "main" or run.get("status") != "completed"
            or run.get("conclusion") != "success"
            or (run.get("repository") or {}).get("full_name") != REPOSITORY
            or (run.get("head_repository") or {}).get("full_name") != REPOSITORY):
        raise ValueError("Image must come from a successful main staging publication")
    sha = run.get("head_sha", "")
    if (not re.fullmatch(r"[0-9a-f]{40}", sha) or target["source_sha"] != sha or manifest != {
            "app": app, "source_sha": sha, "image": target["image"]}):
        raise ValueError("Published image provenance does not match the target")


def verify_published_images(targets):
    for app, target in targets.items():
        image = target["image"]
        package = f"ghcr.io/telente-technologies/nantty-{app}"
        if app not in APPS or not re.fullmatch(re.escape(package) + r"@sha256:[0-9a-f]{64}", image):
            raise ValueError("Image must match the staging app package and SHA256 digest")
        run_id = target["publish_run_id"]
        run = json.loads(subprocess.check_output(
            ["gh", "api", f"repos/{REPOSITORY}/actions/runs/{run_id}"], text=True))
        with tempfile.TemporaryDirectory() as directory:
            subprocess.run(["gh", "run", "download", str(run_id), "-R", REPOSITORY,
                            "-n", f"frontend-provenance-{app}", "-D", directory],
                           check=True, stdout=subprocess.DEVNULL)
            manifest = json.loads((Path(directory) / "image-provenance.json").read_text())
        validate_provenance(app, target, run, manifest)
        subprocess.run(["docker", "manifest", "inspect", image], check=True,
                       stdout=subprocess.DEVNULL)


def main():
    targets = configuration(os.environ["WEB_TARGETS"])
    if sys.argv[1] == "validate":
        print("Validated targets: " + ", ".join(sorted(targets)))
    elif sys.argv[1] == "verify-images":
        verify_published_images(targets)
    elif sys.argv[1] == "deploy":
        if os.environ.get("PAID_AUTHORIZATION") != "authorize-paid-staging":
            raise ValueError("Explicit paid-resource authorization required")
        deploy(targets, os.environ["RESOURCE_GROUP"], os.environ["SUBSCRIPTION_ID"], os.environ["REVISION_SUFFIX"])
    else:
        raise ValueError("Unknown operation")


if __name__ == "__main__":
    main()
