"""Validate inputs and create-only Terraform plans for existing Azure staging infrastructure."""
import hashlib
import importlib.util
import json
import os
from pathlib import Path
import re
import sys

ROOT = Path(__file__).resolve().parents[2]


def load(name, file):
    spec = importlib.util.spec_from_file_location(name, Path(__file__).with_name(file))
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def vault_ref(value):
    return isinstance(value, str) and re.fullmatch(
        r"https://[a-z0-9-]+\.vault\.azure\.net/secrets/[A-Za-z0-9-]+(?:/[A-Fa-f0-9]+)?", value)


def validate_config(targets, config, subscription, group, location, environment_id, identity_id,
                    registry_username, registry_secret, specs):
    if not re.fullmatch(r"[0-9a-fA-F]{8}-(?:[0-9a-fA-F]{4}-){3}[0-9a-fA-F]{12}", subscription):
        raise ValueError("Invalid subscription")
    if not re.fullmatch(r"nantty-stg-[A-Za-z0-9_.()-]{1,70}", group):
        raise ValueError("Resource group must have the staging prefix")
    if not re.fullmatch(r"[a-z][a-z0-9]{2,40}", location):
        raise ValueError("Invalid Azure location")
    prefix = f"/subscriptions/{subscription}/resourceGroups/{group}/providers/"
    for value, resource in [(environment_id, "Microsoft.App/managedEnvironments/"),
                            (identity_id, "Microsoft.ManagedIdentity/userAssignedIdentities/")]:
        if not re.fullmatch(re.escape(prefix + resource) + r"nantty-stg-[a-zA-Z0-9-]+", value, re.I):
            raise ValueError("Environment and identity must belong to the approved staging group")
    if not re.fullmatch(r"[A-Za-z0-9_-]{1,100}", registry_username) or not vault_ref(registry_secret):
        raise ValueError("Registry username and Key Vault secret reference are required")
    if not isinstance(targets, dict) or not targets or not set(targets) <= set(specs):
        raise ValueError("Unknown or empty staging targets")
    if not isinstance(config, dict) or set(config) != set(targets):
        raise ValueError("Every target needs an explicit runtime configuration")
    for name, settings in config.items():
        required = {"external", "cpu", "memory", "min_replicas", "max_replicas"}
        if not isinstance(settings, dict) or not required <= set(settings) or not set(settings) <= required | {"environment", "secret_environment"}:
            raise ValueError("Invalid app settings")
        public_allowed = name in {"admin", "ads", "developer", "sandbox", "seller", "studio", "web", "webapp", "gateway", "realtime"}
        frontend = name in {"admin", "ads", "developer", "sandbox", "seller", "studio", "web", "webapp"}
        if (type(settings["external"]) is not bool or (settings["external"] and not public_allowed)
                or (frontend and not settings["external"])):
            raise ValueError("Private backend services cannot use external ingress")
        if (type(settings["cpu"]) not in (int, float) or not 0 < settings["cpu"] <= 2
                or not re.fullmatch(r"[0-9]+(?:\.[0-9]+)?Gi", settings["memory"])
                or type(settings["min_replicas"]) is not int or type(settings["max_replicas"]) is not int
                or not 1 <= settings["min_replicas"] <= settings["max_replicas"] <= 10):
            raise ValueError("Invalid capacity limits")
        plain, secrets = settings.get("environment", {}), settings.get("secret_environment", {})
        if not isinstance(plain, dict) or not isinstance(secrets, dict) or set(plain) & set(secrets):
            raise ValueError("Invalid or duplicate environment settings")
        for key, value in {**plain, **secrets}.items():
            if not re.fullmatch(r"[A-Z][A-Z0-9_]{0,52}", key) or not isinstance(value, str):
                raise ValueError("Invalid environment variable")
        if any(not vault_ref(value) for value in secrets.values()):
            raise ValueError("Sensitive environment variables require Key Vault references")
        if any(re.search(r"PASSWORD|SECRET|TOKEN|PRIVATE_KEY|DATABASE_URL|CONNECTION_STRING", key)
               for key in plain):
            raise ValueError("Sensitive settings must use Key Vault references")


def validate_plan(plan, targets):
    changes = []
    for entry in plan.get("resource_changes", []):
        if entry.get("mode") == "data":
            if entry["change"]["actions"] not in (["read"], ["no-op"]):
                raise ValueError("Unexpected data source operation")
            continue
        change = entry["change"]
        address = entry["address"]
        match = re.fullmatch(r'azurerm_container_app\.staging\["([a-z0-9-]+)"\]', address)
        if (not match or match.group(1) not in targets or change.get("importing")
                or change["actions"] not in (["create"], ["no-op"])):
            raise ValueError("Bootstrap permits only new staging apps and unchanged resources")
        if (change.get("after") or {}).get("name") != targets[match.group(1)]["name"]:
            raise ValueError("Planned app name does not match the approved target")
        changes.append({"address": address, "change": change})
    if len(changes) != len(targets):
        raise ValueError("Plan does not cover every approved target")
    return hashlib.sha256(json.dumps(sorted(changes, key=lambda item: item["address"]),
                                     sort_keys=True, separators=(",", ":")).encode()).hexdigest()


def inputs():
    env = os.environ
    targets = json.loads(env["TF_VAR_targets"])
    config = json.loads(env["TF_VAR_app_config"])
    specs = {}
    for path in ("web-staging/targets.json", "backend-staging/services.json"):
        specs.update(json.loads((ROOT / "infra/azure" / path).read_text()))
    validate_config(targets, config, env["TF_VAR_subscription_id"], env["TF_VAR_resource_group_name"],
                    env["TF_VAR_location"], env["TF_VAR_container_environment_id"], env["TF_VAR_identity_id"],
                    env["TF_VAR_registry_username"], env["TF_VAR_registry_secret_id"], specs)
    web = load("web", "azure-web-staging.py")
    backend = load("backend", "azure-backend-staging.py")
    front = {key: value for key, value in targets.items() if key in web.APPS}
    services = {key: value for key, value in targets.items() if key in backend.SERVICES}
    if front:
        web.configuration(json.dumps(front))
    if services:
        backend.shared.configuration(json.dumps(services))
    return targets, front, services, web, backend


def main():
    operation = sys.argv[1]
    if operation == "plan":
        targets = json.loads(os.environ["TF_VAR_targets"])
        print(validate_plan(json.load(sys.stdin), targets))
        return
    targets, front, services, web, backend = inputs()
    if operation == "verify-images":
        if front:
            web.verify_published_images(front)
        if services:
            backend.verify_images(services)
        if "go-money" in services:
            backend.verify_money_migration(services)
    elif operation != "validate":
        raise ValueError("Unknown operation")


if __name__ == "__main__":
    main()
