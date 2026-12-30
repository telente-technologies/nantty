"""Build and publish one staging frontend using public configuration only."""
import json
import os
import re
import subprocess
from urllib.parse import urlsplit

APPS = {"admin", "ads", "developer", "sandbox", "seller", "studio", "web", "webapp"}
URL_KEYS = {
    "NEXT_PUBLIC_SITE_URL", "NEXT_PUBLIC_DOCS_SITE_URL", "NEXT_PUBLIC_SANDBOX_PORTAL_URL",
    "NEXT_PUBLIC_DEVELOPER_PORTAL_URL", "NEXT_PUBLIC_NANTTY_WEB_URL", "NEXT_PUBLIC_API_URL",
    "NEXT_PUBLIC_WEBAPP_URL", "NEXT_PUBLIC_MARKETING_SITE_URL", "NEXT_PUBLIC_SELLER_WEB_URL",
    "NEXT_PUBLIC_ADS_MANAGER_URL", "STUDIO_API_URL", "STUDIO_LIVEKIT_URL", "STUDIO_REALTIME_URL",
}
PUBLIC_KEYS = {"NEXT_PUBLIC_GOOGLE_CLIENT_ID", "NEXT_PUBLIC_APPLE_CLIENT_ID",
               "NEXT_PUBLIC_TURNSTILE_SITE_KEY", "NEXT_PUBLIC_MAIL_DOMAIN",
               "NEXT_PUBLIC_APP_STORE_ID", "NEXT_PUBLIC_PLAY_PACKAGE"}
LIST_KEYS = {"STUDIO_WHIP_CONNECT_ORIGINS", "NEXT_PUBLIC_ADS_CHECKOUT_HOSTS"}


def validate_url(value, schemes):
    url = urlsplit(value)
    if (url.scheme not in schemes or not url.hostname or url.username or url.password
            or url.query or url.fragment or any(c.isspace() for c in value)):
        raise ValueError("Invalid public URL")


REQUIRED = {
    "developer": {"NEXT_PUBLIC_SITE_URL", "NEXT_PUBLIC_DOCS_SITE_URL", "NEXT_PUBLIC_SANDBOX_PORTAL_URL", "NEXT_PUBLIC_NANTTY_WEB_URL"},
    "sandbox": {"NEXT_PUBLIC_SITE_URL", "NEXT_PUBLIC_DEVELOPER_PORTAL_URL", "NEXT_PUBLIC_NANTTY_WEB_URL"},
    "studio": {"STUDIO_API_URL", "STUDIO_REALTIME_URL", "STUDIO_LIVEKIT_URL"},
}


def build_args(config, app):
    if app not in APPS:
        raise ValueError("Invalid app")
    if not isinstance(config, dict) or REQUIRED.get(app, set()) - config.keys():
        raise ValueError("Missing required public configuration")
    if not isinstance(config, dict) or set(config) - (URL_KEYS | PUBLIC_KEYS | LIST_KEYS):
        raise ValueError("Unknown build configuration key")
    args = []
    for key, value in sorted(config.items()):
        if not isinstance(value, str) or not value or '\n' in value or '\r' in value:
            raise ValueError("Invalid public value")
        if key in URL_KEYS:
            validate_url(value, {"https", "wss"} if key.startswith("STUDIO_") else {"https"})
        if key in LIST_KEYS:
            for origin in re.split(r"[,\s]+", value):
                validate_url(origin, {"https"})
        args.extend(["--build-arg", f"{key}={value}"])
    return args


def main():
    app = os.environ["APP"]
    sha = os.environ["GITHUB_SHA"]
    if app not in APPS or not re.fullmatch(r"[0-9a-f]{40}", sha):
        raise ValueError("Invalid app or commit")
    args = build_args(json.loads(os.environ["PUBLIC_BUILD_CONFIG"]), app)
    image = f"ghcr.io/telente-technologies/nantty-{app}"
    subprocess.run(["docker", "buildx", "build", "--push", "--metadata-file", "image-metadata.json",
                    "--tag", f"{image}:{sha}", "--file", "containers/frontend/Dockerfile",
                    "--build-arg", f"APP={app}", "--build-arg", f"NANTTY_SOURCE_SHA={sha}", *args, "."], check=True)
    with open("image-metadata.json") as metadata:
        digest = json.load(metadata)["containerimage.digest"]
    if not re.fullmatch(r"sha256:[0-9a-f]{64}", digest):
        raise ValueError("Invalid published digest")
    pinned = f"{image}@{digest}"
    subprocess.run(["docker", "buildx", "imagetools", "inspect", pinned], check=True)
    with open("image-provenance.json", "w") as provenance:
        json.dump({"app": app, "source_sha": sha, "image": pinned}, provenance, sort_keys=True)
    print(f"Published {image}:{sha}\nVerified {pinned}")


if __name__ == "__main__":
    main()
