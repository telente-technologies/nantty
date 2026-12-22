import json
import sys

allowed = {
    "azurerm_resource_group.foundation",
    "azurerm_user_assigned_identity.workload",
}
plan = json.load(sys.stdin)
if plan.get("errored") or plan.get("deferred_changes"):
    sys.exit("Incomplete plan")
for change in plan.get("resource_changes", []):
    actions = change["change"]["actions"]
    if change["address"] not in allowed or actions not in (["no-op"], ["create"], ["update"]):
        sys.exit("Forbidden resource or action")
    if change.get("deposed") or change.get("previous_address") or change["change"].get("importing") is not None:
        sys.exit("Imports, moves and deposed resources are forbidden")
