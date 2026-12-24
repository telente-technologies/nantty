"""Build a trusted release handoff and deploy only reviewed staging revisions."""
import hashlib
import importlib.util
import json
import os
from pathlib import Path
import re
import subprocess
import sys
import tempfile

SCRIPTS = Path(__file__).resolve().parent
REPOSITORY = "telente-technologies/nantty"
WORKFLOW = ".github/workflows/azure-staging-release.yml"


def load(name, filename):
    spec = importlib.util.spec_from_file_location(name, SCRIPTS / filename)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


dependencies = load("dependencies", "azure-staging-dependencies.py")
web = load("web", "azure-web-staging.py")
backend = load("backend", "azure-backend-staging.py")


def digest(value):
    return hashlib.sha256(json.dumps(value, sort_keys=True, separators=(",", ":")).encode()).hexdigest()


def configuration(env):
    front = json.loads(env.get("WEB_TARGETS") or "{}")
    services = json.loads(env.get("BACKEND_TARGETS") or "{}")
    if not front and not services:
        raise ValueError("At least one configured staging target is required")
    if front:
        web.configuration(json.dumps(front))
    if services:
        backend.shared.configuration(json.dumps(services))
    group, subscription, location = (env["RESOURCE_GROUP"], env["SUBSCRIPTION_ID"], env["AZURE_LOCATION"])
    if (not re.fullmatch(r"nantty-stg-[A-Za-z0-9_.()-]{1,70}", group)
            or not re.fullmatch(r"[0-9a-fA-F]{8}-(?:[0-9a-fA-F]{4}-){3}[0-9a-fA-F]{12}", subscription)
            or not re.fullmatch(r"[a-z][a-z0-9]{2,40}", location)):
        raise ValueError("Explicit staging scope is required")
    public = json.loads(env.get("PUBLIC_BUILD_CONFIG") or "{}")
    dependency_targets = dependencies.validate(json.loads(env.get("DEPENDENCY_TARGETS") or "{}"), group, subscription)
    return front, services, public, {"group": group, "subscription": subscription, "location": location,
                                     "dependencies": dependency_targets}


def config_digest(front, services, public, scope):
    return digest({"web": front, "backend": services, "public": public, "scope": scope})


def matrix(front, services):
    return {"include": ([{"kind": "web", "app": app} for app in sorted(front)]
                        + [{"kind": "backend", "app": app} for app in sorted(services)])}


def coverage(front, services):
    expected_web = set(web.SPECS)
    expected_backend = set(backend.SERVICES)
    manual = set(services) & {"go-money"}
    return {
        "web": {"configured": sorted(front), "missing": sorted(expected_web - set(front))},
        "backend": {"configured": sorted(services), "missing": sorted(expected_backend - set(services)),
                    "separate_migration_and_deployment": sorted(manual)},
        "outside_release": ["desktop distribution", "managed email delivery"],
    }


def write_coverage(front, services):
    report = coverage(front, services)
    Path("release-coverage.json").write_text(json.dumps(report, indent=2, sort_keys=True) + "\n")
    summary = os.environ.get("GITHUB_STEP_SUMMARY")
    if summary:
        with open(summary, "a") as output:
            output.write("## Azure staging release coverage\n\n")
            for kind in ("web", "backend"):
                entry = report[kind]
                output.write(f"- {kind} configured: {', '.join(entry['configured']) or 'none'}\n")
                output.write(f"- {kind} missing: {', '.join(entry['missing']) or 'none'}\n")
            manual = report["backend"]["separate_migration_and_deployment"]
            output.write(f"- Separate migration and deployment: {', '.join(manual) or 'none'}\n")
            output.write("- Outside this workflow: desktop distribution and managed email delivery.\n")


def validate_run(run, run_id, sha):
    if (run.get("id") != int(run_id) or run.get("event") not in ("push", "workflow_dispatch") or run.get("head_branch") != "main"
            or run.get("head_sha") != sha or run.get("status") != "completed" or run.get("conclusion") != "success"
            or (run.get("path") or "").split("@", 1)[0] != WORKFLOW
            or (run.get("repository") or {}).get("full_name") != REPOSITORY
            or (run.get("head_repository") or {}).get("full_name") != REPOSITORY):
        raise ValueError("Release must be a successful main-branch publication")


def gh_json(path):
    return json.loads(subprocess.check_output(["gh", "api", f"repos/{REPOSITORY}/{path}"], text=True))


def download(run_id, artifact, filename):
    with tempfile.TemporaryDirectory() as directory:
        subprocess.run(["gh", "run", "download", str(run_id), "-R", REPOSITORY, "-n", artifact, "-D", directory],
                       check=True, stdout=subprocess.DEVNULL)
        return json.loads((Path(directory) / filename).read_text())


def ensure_head(sha):
    if not re.fullmatch(r"[0-9a-f]{40}", sha):
        raise ValueError("Invalid release SHA")
    if gh_json("git/ref/heads/main")["object"]["sha"] != sha:
        raise ValueError("A newer main commit exists; discard this release")


def check_schema(previous, sha):
    subprocess.run(["git", "merge-base", "--is-ancestor", previous, sha], check=True)
    paths = subprocess.check_output(["git", "diff", "--name-only", previous, sha], text=True).splitlines()
    if any("/migrations/" in p or p.endswith((".sql", "schema.prisma")) for p in paths):
        raise ValueError("Database changes require the separately reviewed migration and manual deployment path")


def materialize(front, services, run_id, sha, expected_config):
    ensure_head(sha)
    run = gh_json(f"actions/runs/{run_id}")
    validate_run(run, run_id, sha)
    publication = download(run_id, "azure-release-plan", "release-plan.json")
    if publication != {"config_digest": expected_config}:
        raise ValueError("Release configuration changed after publication")
    result = {"web": {}, "backend": {}}
    for kind, targets in [("web", front), ("backend", services)]:
        for app, target in sorted(targets.items()):
            if app == "go-money":
                print("go-money requires a separate protected migration and manual deployment", file=sys.stderr)
                continue
            check_schema(target["source_sha"], sha)
            artifact = f"{'frontend' if kind == 'web' else 'backend'}-provenance-{app}"
            filename = "image-provenance.json" if kind == "web" else "backend-provenance.json"
            manifest = download(run_id, artifact, filename)
            if manifest.get("app") != app or manifest.get("source_sha") != sha:
                raise ValueError("Published artifact does not match the release")
            item = {**target, "image": manifest["image"], "source_sha": sha, "publish_run_id": int(run_id)}
            if kind == "web":
                web.validate_provenance(app, item, run, manifest)
            else:
                backend.shared.validate_provenance(app, item, run, manifest)
            result[kind][app] = item
    if not result["web"] and not result["backend"]:
        raise ValueError("No automatically deployable targets")
    if result["web"]:
        web.configuration(json.dumps(result["web"]))
    if result["backend"]:
        backend.shared.configuration(json.dumps(result["backend"]))
    return result


def check_resources(targets, scope):
    for kind in ("backend", "web"):
        for target in targets[kind].values():
            name = target["name"]
            resource = web.az("containerapp", "show", "--name", name, "--resource-group", scope["group"],
                              "--subscription", scope["subscription"])
            expected = (f"/subscriptions/{scope['subscription']}/resourceGroups/{scope['group']}"
                        f"/providers/Microsoft.App/containerApps/{name}")
            if ((resource.get("id") or "").lower() != expected.lower()
                    or (resource.get("location") or "").lower().replace(" ", "") != scope["location"]
                    or (resource.get("tags") or {}).get("environment") != "staging"
                    or ((resource.get("properties") or {}).get("environmentId")
                        or (resource.get("properties") or {}).get("managedEnvironmentId") or "").lower()
                       != scope["dependencies"]["container_environment"].lower()):
                raise ValueError("Resource is outside the approved staging scope")


def deploy(targets, scope, suffix):
    dependencies.verify(scope["dependencies"], scope, web.az)
    check_resources(targets, scope)
    previous = []
    for kind, module in [("backend", backend.shared), ("web", web)]:
        for app, target in sorted(targets[kind].items()):
            common, old, revision, _, _ = module.prepare_target(app, target, scope["group"], scope["subscription"], suffix)
            previous.append((common, old))
    try:
        if targets["backend"]:
            backend.deploy(targets["backend"], scope["group"], scope["subscription"], suffix)
        if targets["web"]:
            web.deploy(targets["web"], scope["group"], scope["subscription"], suffix)
    except Exception:
        failed = []
        for common, old in reversed(previous):
            try:
                web.az("containerapp", "ingress", "traffic", "set", *common, "--revision-weight", old + "=100")
                web.wait_revision(common, old)
                backend.verify_traffic(common, old)
            except Exception:
                failed.append(old)
        if failed:
            print("Rollback verification failed for: " + ", ".join(failed), file=sys.stderr)
        raise


def main():
    operation = sys.argv[1]
    front, services, public, scope = configuration(os.environ)
    config_hash = config_digest(front, services, public, scope)
    if operation == "publish-plan":
        # Validate public build arguments without running a build.
        module = load("frontend_publish", "../../containers/frontend/publish.py")
        for app in front:
            module.build_args(public, app)
        Path("release-plan.json").write_text(json.dumps({"config_digest": config_hash}))
        write_coverage(front, services)
        with open(os.environ["GITHUB_OUTPUT"], "a") as output:
            output.write("matrix=" + json.dumps(matrix(front, services), separators=(",", ":")) + "\n")
            output.write("config_digest=" + config_hash + "\n")
    elif operation == "check-public":
        if config_hash != os.environ["EXPECTED_CONFIG_DIGEST"]:
            raise ValueError("Release configuration differs from the approved plan")
    elif operation in ("deploy-plan", "deploy"):
        run_id, sha = os.environ["PUBLICATION_RUN_ID"], os.environ["PUBLICATION_SHA"]
        targets = materialize(front, services, run_id, sha, config_hash)
        release_hash = digest({"targets": targets, "scope": scope, "sha": sha, "run": run_id})
        if operation == "deploy-plan":
            print("Release deployment digest: " + release_hash)
            with open(os.environ["GITHUB_OUTPUT"], "a") as output:
                output.write("digest=" + release_hash + "\n")
        else:
            if release_hash != os.environ["EXPECTED_DIGEST"]:
                raise ValueError("Deployment targets changed after approval")
            if os.environ.get("DEPLOY_AUTHORIZATION") != "authorize-staging-release":
                raise ValueError("Protected staging approval is required")
            if any(targets.values()):
                if targets["backend"]:
                    backend.verify_images(targets["backend"])
                if targets["web"]:
                    web.verify_published_images(targets["web"])
                deploy(targets, scope, os.environ["REVISION_SUFFIX"])
    else:
        raise ValueError("Unknown release operation")


if __name__ == "__main__":
    main()
