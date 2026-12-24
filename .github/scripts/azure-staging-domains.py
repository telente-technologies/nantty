"""Create-only staging DNS and managed Container Apps certificate bindings."""
import hashlib
import json
import os
import re
import subprocess
import shlex
import sys
import time
import urllib.error
import urllib.parse
import urllib.request

PUBLIC_APPS = {"admin", "ads", "developer", "sandbox", "seller", "studio", "web", "webapp", "gateway", "realtime"}


def validate_targets(raw, group, subscription, location, zone):
    targets = json.loads(raw)
    if (not re.fullmatch(r"nantty-stg-[A-Za-z0-9_.()-]{1,70}", group)
            or not re.fullmatch(r"[0-9a-fA-F]{8}-(?:[0-9a-fA-F]{4}-){3}[0-9a-fA-F]{12}", subscription)
            or not re.fullmatch(r"[a-z][a-z0-9]{2,40}", location)
            or not re.fullmatch(r"[0-9a-f]{32}", zone)):
        raise ValueError("Explicit staging scope and Cloudflare zone are required")
    if not isinstance(targets, dict) or not targets or not set(targets) <= PUBLIC_APPS:
        raise ValueError("Only approved public staging applications may have domains")
    hosts = list(targets.values())
    if len(set(hosts)) != len(hosts) or any(
            not isinstance(host, str) or not re.fullmatch(
                r"(?:[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\.)*staging\.nantty\.com", host)
            for host in hosts):
        raise ValueError("Domains must be unique names under staging.nantty.com")
    return targets


def az(*args):
    result = subprocess.run(["az", *args, "--only-show-errors", "-o", "json"], check=True,
                            capture_output=True, text=True)
    return json.loads(result.stdout) if result.stdout.strip() else None


def cf(method, path, token, payload=None):
    data = json.dumps(payload).encode() if payload is not None else None
    request = urllib.request.Request("https://api.cloudflare.com/client/v4" + path, data=data, method=method,
                                     headers={"Authorization": "Bearer " + token, "Content-Type": "application/json"})
    try:
        with urllib.request.urlopen(request, timeout=30) as response:
            result = json.load(response)
    except (OSError, ValueError) as error:
        raise RuntimeError("Cloudflare request failed; inspect the zone before retrying") from error
    if not result.get("success"):
        raise RuntimeError("Cloudflare rejected the request; inspect the zone before retrying")
    return result


def desired_records(host, fqdn, verification):
    if not re.fullmatch(r"[a-z0-9.-]+\.azurecontainerapps\.io", fqdn or ""):
        raise ValueError("Unexpected Container Apps ingress hostname")
    if not re.fullmatch(r"[A-Za-z0-9_+/=-]{16,256}", verification or ""):
        raise ValueError("Missing or invalid Azure domain verification ID")
    return [{"type": "CNAME", "name": host, "content": fqdn, "ttl": 600, "proxied": False},
            {"type": "TXT", "name": "asuid." + host, "content": verification, "ttl": 600}]


def needs_create(records, desired):
    if not records:
        return True
    def canonical(value):
        return value.rstrip(".").lower()
    if (len(records) != 1 or records[0].get("type") != desired["type"]
            or canonical(records[0].get("name", "")) != canonical(desired["name"])
            or (records[0].get("content", "") != desired["content"] if desired["type"] == "TXT"
                else canonical(records[0].get("content", "")) != canonical(desired["content"]))
            or (desired["type"] == "CNAME" and records[0].get("proxied") is not False)):
        raise ValueError("Existing DNS record differs; no records will be overwritten")
    return False


def lookup(zone, name, token):
    query = urllib.parse.urlencode({"name": name, "per_page": 100})
    result = cf("GET", f"/zones/{zone}/dns_records?{query}", token)
    if (result.get("result_info") or {}).get("total_pages", 1) > 1:
        raise ValueError("Unexpected DNS pagination")
    return result["result"]


def prepare(targets, group, subscription, location, zone, token):
    if cf("GET", f"/zones/{zone}", token)["result"].get("name") != "nantty.com":
        raise ValueError("Cloudflare zone must be nantty.com")
    plans = []
    for app, host in sorted(targets.items()):
        name = "nantty-stg-" + {"webapp": "webapp"}.get(app, app)
        common = ["--name", name, "--resource-group", group, "--subscription", subscription]
        resource = az("containerapp", "show", *common)
        expected = f"/subscriptions/{subscription}/resourceGroups/{group}/providers/Microsoft.App/containerApps/{name}"
        props = resource.get("properties") or {}
        ingress = (props.get("configuration") or {}).get("ingress") or {}
        if ((resource.get("id") or "").lower() != expected.lower()
                or (resource.get("location") or "").lower().replace(" ", "") != location
                or (resource.get("tags") or {}).get("environment") != "staging"
                or ingress.get("external") is not True):
            raise ValueError("App must be a public staging target in the approved scope")
        records = desired_records(host, ingress.get("fqdn"), props.get("customDomainVerificationId"))
        actions = [(record, needs_create(lookup(zone, record["name"], token), record)) for record in records]
        domains = [d for d in ingress.get("customDomains", []) if d.get("name", "").lower() == host]
        if len(domains) > 1:
            raise ValueError("Ambiguous existing hostname binding")
        bound = bool(domains and domains[0].get("bindingType") == "SniEnabled" and domains[0].get("certificateId"))
        plans.append({"app": app, "host": host, "records": actions, "added": bool(domains), "bound": bound,
                      "common": common, "environment_id": props.get("managedEnvironmentId") or props.get("environmentId")})
        prefix = f"/subscriptions/{subscription}/resourceGroups/{group}/providers/Microsoft.App/managedEnvironments/"
        if not (plans[-1]["environment_id"] or "").lower().startswith(prefix.lower()):
            raise ValueError("Container Apps environment must belong to the approved staging group")
    return plans


def fingerprint(plans, zone, group, subscription, location):
    scope = {"plans": plans, "zone": zone, "group": group, "subscription": subscription, "location": location}
    return hashlib.sha256(json.dumps(scope, sort_keys=True, separators=(",", ":")).encode()).hexdigest()


def wait_dns(record, sleep=time.sleep):
    for _ in range(36):
        result = subprocess.run(["dig", "+short", record["type"], record["name"]], capture_output=True,
                                text=True, check=True, timeout=15)
        values = result.stdout.strip().splitlines()
        if record["type"] == "TXT":
            values = ["".join(shlex.split(value)) for value in values]
        else:
            values = [value.rstrip(".").lower() for value in values]
        if record["content"].rstrip(".").lower() in [value.lower() for value in values]:
            return
        sleep(10)
    raise RuntimeError("DNS propagation is incomplete; inspect records before retrying")


def verify_https(plan, sleep=time.sleep):
    class NoRedirect(urllib.request.HTTPRedirectHandler):
        def redirect_request(self, *args, **kwargs):
            return None

    from pathlib import Path
    root = Path(__file__).resolve().parents[2] / "infra/azure"
    specs = {**json.loads((root / "web-staging/targets.json").read_text()),
             **json.loads((root / "backend-staging/services.json").read_text())}
    url = "https://" + plan["host"] + specs[plan["app"]]["health_path"]
    opener = urllib.request.build_opener(NoRedirect)
    for _ in range(36):
        try:
            with opener.open(url, timeout=10) as response:
                if response.status == 200:
                    return
        except OSError:
            pass
        sleep(10)
    raise RuntimeError("HTTPS health verification failed; inspect the binding and application")


def apply(plans, zone, token, group, subscription):
    for plan in plans:
        for record, create in plan["records"]:
            current = needs_create(lookup(zone, record["name"], token), record)
            if current != create:
                raise ValueError("DNS changed after planning; re-plan before applying")
    for plan in plans:
        for record, create in plan["records"]:
            if create:
                if not needs_create(lookup(zone, record["name"], token), record):
                    raise ValueError("DNS changed during apply")
                cf("POST", f"/zones/{zone}/dns_records", token, record)
        for record, _ in plan["records"]:
            wait_dns(record)
        if not plan["added"]:
            az("containerapp", "hostname", "add", *plan["common"], "--hostname", plan["host"])
        if not plan["bound"]:
            az("containerapp", "hostname", "bind", *plan["common"], "--hostname", plan["host"],
               "--environment", plan["environment_id"], "--validation-method", "CNAME")
        verify_https(plan)


def main():
    env = os.environ
    targets = validate_targets(env["DOMAIN_TARGETS"], env["RESOURCE_GROUP"], env["SUBSCRIPTION_ID"],
                               env["AZURE_LOCATION"], env["CLOUDFLARE_ZONE_ID"])
    token = env["CLOUDFLARE_DNS_TOKEN"]
    if not token:
        raise ValueError("Cloudflare DNS token is required")
    plans = prepare(targets, env["RESOURCE_GROUP"], env["SUBSCRIPTION_ID"], env["AZURE_LOCATION"],
                    env["CLOUDFLARE_ZONE_ID"], token)
    digest = fingerprint(plans, env["CLOUDFLARE_ZONE_ID"], env["RESOURCE_GROUP"],
                         env["SUBSCRIPTION_ID"], env["AZURE_LOCATION"])
    if sys.argv[1] == "plan":
        print("Staging domain plan digest: " + digest)
        with open(env["GITHUB_OUTPUT"], "a") as output:
            output.write("digest=" + digest + "\n")
    elif sys.argv[1] == "apply":
        if env.get("DOMAIN_AUTHORIZATION") != "authorize-staging-dns-tls" or digest != env.get("EXPECTED_DIGEST"):
            raise ValueError("Explicit authorization and unchanged domain plan required")
        apply(plans, env["CLOUDFLARE_ZONE_ID"], token, env["RESOURCE_GROUP"], env["SUBSCRIPTION_ID"])
    else:
        raise ValueError("Unknown operation")


if __name__ == "__main__":
    main()
