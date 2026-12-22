import json
import os
from pathlib import Path
import subprocess
import sys
import unittest

SCRIPTS = Path(__file__).resolve().parents[1]
KEYS = (
    "ARM_CLIENT_ID", "ARM_TENANT_ID", "ARM_SUBSCRIPTION_ID", "STATE_ACCOUNT", "STATE_CONTAINER",
    "STATE_KEY", "TF_VAR_location", "TF_VAR_resource_group_name",
    "TF_VAR_workload_identity_name",
)


class AzureStagingTests(unittest.TestCase):
    def digest(self, values):
        return subprocess.run(
            [sys.executable, str(SCRIPTS / "azure-staging-config-digest.py")],
            env={**os.environ, **values}, capture_output=True, text=True,
        )

    def test_configuration_binding(self):
        values = {key: f"value-{key}" for key in KEYS}
        first = self.digest(values)
        self.assertEqual(first.returncode, 0)
        self.assertEqual(first.stdout, self.digest(values).stdout)
        for key in KEYS:
            with self.subTest(key=key):
                changed = self.digest({**values, key: "different"})
                self.assertNotEqual(first.stdout, changed.stdout)
                self.assertNotEqual(self.digest({**values, key: ""}).returncode, 0)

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
