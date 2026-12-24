import argparse
import json
from pathlib import Path
import re
import subprocess

ROOT = Path(__file__).resolve().parents[2]
MANIFEST = ROOT / "infra/azure/backend-staging/services.json"
SERVICES = json.loads(MANIFEST.read_text())


def select(service):
    if service == "all":
        return sorted(SERVICES)
    if service not in SERVICES:
        raise ValueError("Unknown backend service")
    return [service]


def validate():
    names = set()
    for service, spec in SERVICES.items():
        if not re.fullmatch(r"[a-z][a-z0-9-]*", service):
            raise ValueError("Invalid service name")
        if set(spec) != {"dockerfile", "context", "port", "health_path", "readiness_path", "name"}:
            raise ValueError("Invalid service specification")
        if not re.fullmatch(r"nantty-stg-[a-z0-9-]{1,21}", spec["name"]) or spec["name"] in names:
            raise ValueError("Invalid or duplicate staging target")
        names.add(spec["name"])
        for key in ("dockerfile", "context"):
            path = (ROOT / spec[key]).resolve()
            if not path.is_relative_to(ROOT) or not path.exists():
                raise ValueError("Invalid build path")
        if not (ROOT / spec["dockerfile"]).is_file() or not (ROOT / spec["context"]).is_dir():
            raise ValueError("Invalid Docker build context")
        if not 1 <= spec["port"] <= 65535 or spec["health_path"] != spec["readiness_path"]:
            raise ValueError("Invalid readiness configuration")


def build(service, sha, publish):
    validate()
    if service not in SERVICES or not re.fullmatch(r"[0-9a-f]{40}", sha):
        raise ValueError("Invalid service or source SHA")
    spec = SERVICES[service]
    image = f"ghcr.io/telente-technologies/nantty-{service}"
    command = ["docker", "buildx", "build", "--platform", "linux/amd64",
               "--file", spec["dockerfile"], "--label",
               f"org.opencontainers.image.revision={sha}"]
    if publish:
        command += ["--push", "--metadata-file", "backend-image-metadata.json",
                    "--tag", f"{image}:{sha}"]
    else:
        command += ["--load", "--tag", f"nantty-ci/{service}:{sha}"]
    subprocess.run([*command, spec["context"]], cwd=ROOT, check=True)
    if publish:
        digest = json.loads((ROOT / "backend-image-metadata.json").read_text())["containerimage.digest"]
        if not re.fullmatch(r"sha256:[0-9a-f]{64}", digest):
            raise ValueError("Invalid published image digest")
        pinned = f"{image}@{digest}"
        subprocess.run(["docker", "buildx", "imagetools", "inspect", pinned], check=True)
        (ROOT / "backend-provenance.json").write_text(json.dumps(
            {"app": service, "source_sha": sha, "image": pinned}, sort_keys=True))


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("operation", choices=["matrix", "validate", "build", "publish"])
    parser.add_argument("--service", default="all")
    parser.add_argument("--sha", default="")
    args = parser.parse_args()
    if args.operation == "matrix":
        validate()
        print(json.dumps(select(args.service), separators=(",", ":")))
    elif args.operation == "validate":
        validate()
    else:
        build(args.service, args.sha, args.operation == "publish")


if __name__ == "__main__":
    main()
