import hashlib
import json
import os

keys = (
    "ARM_CLIENT_ID", "ARM_TENANT_ID", "ARM_SUBSCRIPTION_ID", "STATE_ACCOUNT", "STATE_CONTAINER",
    "STATE_KEY", "TF_VAR_location", "TF_VAR_resource_group_name",
    "TF_VAR_workload_identity_name",
)
values = [os.environ[key] for key in keys]
if any(not value for value in values):
    raise SystemExit("Missing staging configuration")
digest = hashlib.sha256(json.dumps(values, separators=(",", ":")).encode()).hexdigest()
print(f"digest={digest}")
