import importlib.util
from pathlib import Path
import unittest


spec = importlib.util.spec_from_file_location("dependencies", Path(__file__).resolve().parents[1] / "azure-staging-dependencies.py")
dependencies = importlib.util.module_from_spec(spec)
spec.loader.exec_module(dependencies)
SUB = "11111111-1111-1111-1111-111111111111"
GROUP = "nantty-stg-apps"
SCOPE = {"subscription": SUB, "group": GROUP, "location": "swedencentral"}


def targets():
    types = {"container_environment": "Microsoft.App/managedEnvironments",
             "postgres": "Microsoft.DBforPostgreSQL/flexibleServers",
             "cache": "Microsoft.Cache/redis", "broker": "Microsoft.App/containerApps",
             "storage": "Microsoft.Storage/storageAccounts", "vault": "Microsoft.KeyVault/vaults"}
    return {key: f"/subscriptions/{SUB}/resourceGroups/{GROUP}/providers/{value}/{key}" for key, value in types.items()}


def resource(*args):
    resource_id = args[3]
    parts = resource_id.split("/")
    return {"id": resource_id, "type": "/".join(parts[6:8]), "location": "swedencentral",
            "tags": {"environment": "staging"}, "properties": {
                "provisioningState": "Succeeded", "state": "Ready",
                "template": {"containers": [{"image": "registry.example/rabbitmq:3"}]}}}


class DependencyTests(unittest.TestCase):
    def test_requires_exact_scoped_resources(self):
        valid = targets()
        dependencies.validate(valid, GROUP, SUB)
        for bad in [{}, {**valid, "postgres": valid["postgres"].replace(SUB, "other")},
                    {**valid, "vault": valid["vault"].replace(GROUP, "production")},
                    {**valid, "cache": valid["storage"]}]:
            with self.subTest(bad=bad), self.assertRaises(ValueError):
                dependencies.validate(bad, GROUP, SUB)

    def test_verifies_live_metadata_without_writing(self):
        dependencies.verify(targets(), SCOPE, resource)
        for field, value in [("location", "other"), ("tags", {"environment": "production"}),
                             ("id", "/other")]:
            def altered(*args):
                return {**resource(*args), field: value}
            with self.subTest(field=field), self.assertRaises(ValueError):
                dependencies.verify(targets(), SCOPE, altered)

    def test_rejects_unready_database_and_wrong_broker(self):
        for kind in ("postgres", "broker"):
            def altered(*args):
                result = resource(*args)
                if args[3] == targets()[kind]:
                    result["properties"]["state"] = "Starting"
                    result["properties"]["template"]["containers"] = [{"image": "other:latest"}]
                return result
            with self.subTest(kind=kind), self.assertRaises(ValueError):
                dependencies.verify(targets(), SCOPE, altered)
