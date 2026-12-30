import hashlib
import json
import os
import sys

keys = (
    "PLAN_CLIENT_ID", "APPLY_CLIENT_ID", "ARM_TENANT_ID", "ARM_SUBSCRIPTION_ID",
    "STATE_ACCOUNT", "STATE_CONTAINER", "STATE_KEY", "TF_VAR_location",
    "TF_VAR_resource_group_name", "TF_VAR_workload_identity_name",
)


def configuration_digest(role, env):
    if role not in ("plan", "apply"):
        raise ValueError("Invalid workflow role")
    values = [env.get(key, "") for key in keys]
    if any(not value.strip() for value in values):
        raise ValueError("Missing staging configuration")
    if env["PLAN_CLIENT_ID"].lower() == env["APPLY_CLIENT_ID"].lower():
        raise ValueError("Plan and apply identities must differ")
    if env.get("ARM_CLIENT_ID", "").lower() != env[role.upper() + "_CLIENT_ID"].lower():
        raise ValueError("Unexpected workflow identity")
    if env.get("TF_VAR_subscription_id") != env["ARM_SUBSCRIPTION_ID"]:
        raise ValueError("Subscription mismatch")
    return hashlib.sha256(json.dumps(values, separators=(",", ":")).encode()).hexdigest()


if __name__ == "__main__":
    try:
        print("digest=" + configuration_digest(sys.argv[1], os.environ))
    except (ValueError, IndexError) as error:
        sys.exit(str(error))
