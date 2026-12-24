import re


TYPES = {
    "container_environment": {"microsoft.app/managedenvironments"},
    "postgres": {"microsoft.dbforpostgresql/flexibleservers"},
    "cache": {"microsoft.cache/redis", "microsoft.cache/redisenterprise"},
    "broker": {"microsoft.app/containerapps"},
    "storage": {"microsoft.storage/storageaccounts"},
    "vault": {"microsoft.keyvault/vaults"},
}


def validate(targets, group, subscription):
    if not isinstance(targets, dict) or set(targets) != set(TYPES):
        raise ValueError("Every staging dependency must have an explicit resource ID")
    for kind, resource_id in targets.items():
        if not isinstance(resource_id, str):
            raise ValueError("Invalid staging dependency resource ID")
        parts = resource_id.split("/")
        if (len(parts) != 9 or parts[0] or parts[1].lower() != "subscriptions"
                or parts[2].lower() != subscription.lower() or parts[3].lower() != "resourcegroups"
                or parts[4].lower() != group.lower() or parts[5].lower() != "providers"
                or not re.fullmatch(r"[A-Za-z0-9_.()-]+", parts[8])
                or (parts[6] + "/" + parts[7]).lower() not in TYPES[kind]):
            raise ValueError("Dependency is outside the approved staging scope: " + kind)
    if len({value.lower() for value in targets.values()}) != len(targets):
        raise ValueError("Staging dependency IDs must be distinct")
    return targets


def verify(targets, scope, az):
    validate(targets, scope["group"], scope["subscription"])
    for kind, resource_id in sorted(targets.items()):
        resource = az("resource", "show", "--ids", resource_id, "--subscription", scope["subscription"])
        properties = resource.get("properties") or {}
        if ((resource.get("id") or "").lower() != resource_id.lower()
                or (resource.get("location") or "").lower().replace(" ", "") != scope["location"]
                or (resource.get("tags") or {}).get("environment") != "staging"
                or (resource.get("type") or "").lower() not in TYPES[kind]):
            raise ValueError("Dependency does not match the approved staging scope: " + kind)
        state = properties.get("provisioningState")
        if state is not None and state.lower() != "succeeded":
            raise ValueError("Dependency provisioning is incomplete: " + kind)
        if kind == "postgres" and (properties.get("state") or "").lower() != "ready":
            raise ValueError("PostgreSQL is not ready")
        if kind == "broker":
            containers = (properties.get("template") or {}).get("containers") or []
            if not any(re.search(r"(?:^|/)rabbitmq(?:[:@]|$)", c.get("image") or "", re.I) for c in containers):
                raise ValueError("The staging broker must run the reviewed RabbitMQ image")
