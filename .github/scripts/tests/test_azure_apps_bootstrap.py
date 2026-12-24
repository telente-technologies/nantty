import importlib.util
from pathlib import Path
import unittest

SCRIPTS = Path(__file__).resolve().parents[1]
spec = importlib.util.spec_from_file_location("bootstrap", SCRIPTS / "azure-apps-bootstrap.py")
bootstrap = importlib.util.module_from_spec(spec)
spec.loader.exec_module(bootstrap)
SUB = "12345678-1234-1234-1234-123456789abc"
GROUP = "nantty-stg-apps"
PREFIX = f"/subscriptions/{SUB}/resourceGroups/{GROUP}/providers/"
ENV = PREFIX + "Microsoft.App/managedEnvironments/nantty-stg-env"
IDENTITY = PREFIX + "Microsoft.ManagedIdentity/userAssignedIdentities/nantty-stg-apps"
VAULT = "https://nanttystg.vault.azure.net/secrets/registry"
TARGETS = {"go-money": {"name": "nantty-stg-go-money"}}
SPECS = {"go-money": {}, "web": {}}


def settings():
    return {"external": False, "cpu": 0.5, "memory": "1Gi", "min_replicas": 1, "max_replicas": 2,
            "secret_environment": {"DATABASE_URL": "https://nanttystg.vault.azure.net/secrets/db"}}


def validate(config, **overrides):
    values = dict(targets=TARGETS, config=config, subscription=SUB, group=GROUP, location="swedencentral",
                  environment_id=ENV, identity_id=IDENTITY, registry_username="nantty",
                  registry_secret=VAULT, specs=SPECS)
    bootstrap.validate_config(**{**values, **overrides})


class BootstrapTests(unittest.TestCase):
    def test_requires_staging_resources_and_secret_references(self):
        validate({"go-money": settings()})
        for overrides in [{"group": "production"}, {"environment_id": ENV.replace(SUB, "other")},
                          {"identity_id": IDENTITY.replace(GROUP, "production")},
                          {"registry_secret": "plain-password"}, {"location": ""}]:
            with self.subTest(overrides=overrides), self.assertRaises(ValueError):
                validate({"go-money": settings()}, **overrides)
        for changed in [{"external": True}, {"environment": {"DATABASE_URL": "plain"}},
                        {"secret_environment": {"DATABASE_URL": "plain"}},
                        {"min_replicas": 0}, {"max_replicas": 100}]:
            with self.subTest(changed=changed), self.assertRaises(ValueError):
                validate({"go-money": {**settings(), **changed}})

    def test_requires_complete_runtime_config(self):
        with self.assertRaises(ValueError):
            validate({})
        with self.assertRaises(ValueError):
            validate({"go-money": settings(), "web": settings()})

    def test_plan_rejects_replacements_and_unknown_resources(self):
        entry = {"mode": "managed", "address": 'azurerm_container_app.staging["go-money"]',
                 "change": {"actions": ["create"], "after": {"name": "nantty-stg-go-money"}}}
        digest = bootstrap.validate_plan({"resource_changes": [entry]}, TARGETS)
        self.assertEqual(len(digest), 64)
        for actions in [["delete"], ["delete", "create"], ["update"]]:
            changed = {**entry, "change": {**entry["change"], "actions": actions}}
            with self.subTest(actions=actions), self.assertRaises(ValueError):
                bootstrap.validate_plan({"resource_changes": [changed]}, TARGETS)
        with self.assertRaises(ValueError):
            bootstrap.validate_plan({"resource_changes": [{**entry, "address": "other.resource"}]}, TARGETS)
        with self.assertRaises(ValueError):
            bootstrap.validate_plan({"resource_changes": []}, TARGETS)
