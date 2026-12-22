import importlib.util
import json
from pathlib import Path
import subprocess
import sys
import unittest

SCRIPTS = Path(__file__).resolve().parents[1]
spec = importlib.util.spec_from_file_location("config", SCRIPTS / "azure-staging-config-digest.py")
config = importlib.util.module_from_spec(spec)
spec.loader.exec_module(config)


class AzureStagingTests(unittest.TestCase):
    def test_configuration_binding(self):
        values = {key: f"value-{key}" for key in config.keys}
        values["TF_VAR_subscription_id"] = values["ARM_SUBSCRIPTION_ID"]
        plan = {**values, "ARM_CLIENT_ID": values["PLAN_CLIENT_ID"]}
        apply = {**values, "ARM_CLIENT_ID": values["APPLY_CLIENT_ID"]}
        digest = config.configuration_digest("plan", plan)
        self.assertEqual(digest, config.configuration_digest("apply", apply))
        for key in config.keys:
            with self.subTest(key=key):
                changed = {**plan, key: "different"}
                if key == "ARM_SUBSCRIPTION_ID":
                    changed["TF_VAR_subscription_id"] = "different"
                if key == "PLAN_CLIENT_ID":
                    changed["ARM_CLIENT_ID"] = "different"
                self.assertNotEqual(digest, config.configuration_digest("plan", changed))
                with self.assertRaises(ValueError):
                    config.configuration_digest("plan", {**plan, key: ""})
        with self.assertRaises(ValueError):
            config.configuration_digest("apply", plan)
        with self.assertRaises(ValueError):
            config.configuration_digest("plan", {**plan, "APPLY_CLIENT_ID": plan["PLAN_CLIENT_ID"]})
        with self.assertRaises(ValueError):
            config.configuration_digest("plan", {**plan, "TF_VAR_subscription_id": ""})
        with self.assertRaises(ValueError):
            config.configuration_digest("other", plan)

    def test_plan_rejects_replacements_and_moves(self):
        def check(change):
            return subprocess.run(
                [sys.executable, str(SCRIPTS / "check-azure-plan.py")],
                input=json.dumps({"resource_changes": [change]}), capture_output=True, text=True,
            ).returncode
        change = {"address": "azurerm_resource_group.foundation", "change": {"actions": ["create"]}}
        self.assertEqual(check(change), 0)
        self.assertNotEqual(check({**change, "change": {"actions": ["delete", "create"]}}), 0)
        self.assertNotEqual(check({**change, "previous_address": "old"}), 0)
        self.assertNotEqual(check({**change, "change": {"actions": ["no-op"], "importing": {"id": "existing"}}}), 0)
        self.assertNotEqual(check({**change, "deposed": "old"}), 0)
        self.assertNotEqual(check({**change, "address": "unexpected"}), 0)


if __name__ == "__main__":
    unittest.main()
