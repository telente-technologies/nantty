import importlib.util
import json
from pathlib import Path
import unittest
from unittest.mock import patch

SCRIPTS = Path(__file__).resolve().parents[1]


def load(name, filename):
    spec = importlib.util.spec_from_file_location(name, SCRIPTS / filename)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


migration = load("money_migration", "azure-money-migrations.py")
backend = migration.backend
SUB = "12345678-1234-1234-1234-123456789abc"
GROUP = "nantty-staging"
LOCATION = "swedencentral"
TARGET = {"name": "nantty-stg-go-money",
          "image": "ghcr.io/telente-technologies/nantty-go-money@sha256:" + "a" * 64,
          "health_url": "https://money.example/readyz", "publish_run_id": 123,
          "source_sha": "b" * 40}


def job():
    return {"id": f"/subscriptions/{SUB}/resourceGroups/{GROUP}/providers/Microsoft.App/jobs/{migration.JOB}",
            "location": LOCATION, "tags": {"environment": "staging"},
            "properties": {"configuration": {"triggerType": "Manual", "replicaRetryLimit": 0,
                           "manualTriggerConfig": {"parallelism": 1, "replicaCompletionCount": 1}},
                           "template": {"containers": [{"args": ["--migrate-money"],
                              "env": [{"name": "MONEY_MIGRATION_DATABASE_URL", "secretRef": "migration-db"}]}]}}}


def execution(state="Succeeded", image=None):
    return {"properties": {"status": state, "template": {"containers": [
        {"image": image or TARGET["image"], "command": ["/app"], "args": ["--migrate-money"]}]}}}


class MoneyMigrationTests(unittest.TestCase):
    def test_configuration_restricts_service_and_identity(self):
        self.assertEqual(migration.configuration(json.dumps({"go-money": TARGET}), GROUP, SUB), TARGET)
        for group, sub in [("", SUB), (GROUP, "other")]:
            with self.assertRaises(ValueError):
                migration.configuration(json.dumps({"go-money": TARGET}), group, sub)
        with self.assertRaises(ValueError):
            migration.configuration(json.dumps({"go-money": {**TARGET, "name": "other"}}), GROUP, SUB)

    def test_job_requires_staging_identity_and_secret_reference(self):
        migration.check_job(job(), GROUP, SUB, LOCATION)
        for group, sub, loc in [("other", SUB, LOCATION), (GROUP, SUB, "other")]:
            with self.assertRaises(ValueError):
                migration.check_job(job(), group, sub, loc)
        bad = job()
        bad["properties"]["template"]["containers"][0]["env"][0] = {
            "name": "MONEY_MIGRATION_DATABASE_URL", "value": "literal"}
        with self.assertRaises(ValueError):
            migration.check_job(bad, GROUP, SUB, LOCATION)
        bad = job()
        bad["properties"]["configuration"]["replicaRetryLimit"] = 1
        with self.assertRaises(ValueError):
            migration.check_job(bad, GROUP, SUB, LOCATION)

    def test_success_requires_matching_execution(self):
        with patch.object(migration.shared, "az", side_effect=[job(), [], {"name": "job-123"}, execution()]):
            receipt = migration.run(TARGET, GROUP, SUB, LOCATION, sleep=lambda _: None)
        self.assertEqual(receipt["execution"], "job-123")
        self.assertEqual(receipt["image"], TARGET["image"])
        with patch.object(migration.shared, "az", side_effect=[job(), [], {"name": "job-123"}, execution(image="other")]):
            with self.assertRaises(ValueError):
                migration.run(TARGET, GROUP, SUB, LOCATION, sleep=lambda _: None)

    def test_active_failed_and_unknown_executions_fail_closed(self):
        with patch.object(migration.shared, "az", side_effect=[job(), [{"properties": {"status": "Running"}}]]) as az:
            with self.assertRaises(ValueError):
                migration.run(TARGET, GROUP, SUB, LOCATION)
            self.assertEqual(az.call_count, 2)
        with patch.object(migration.shared, "az", side_effect=[job(), [], {"name": "job-123"}, execution("Failed")]):
            with self.assertRaises(ValueError):
                migration.run(TARGET, GROUP, SUB, LOCATION)

    def test_receipt_binds_image_environment_and_successful_workflow(self):
        run = {"id": 456, "event": "workflow_dispatch", "head_branch": "main", "status": "completed",
               "conclusion": "success", "repository": {"full_name": backend.shared.REPOSITORY},
               "head_repository": {"full_name": backend.shared.REPOSITORY},
               "path": ".github/workflows/azure-money-migrations.yml"}
        receipt = {"source_sha": TARGET["source_sha"], "image": TARGET["image"], "subscription": SUB,
                   "resource_group": GROUP, "location": LOCATION, "job": migration.JOB, "execution": "job-123"}
        backend.validate_money_receipt(TARGET, run, receipt, "456", GROUP, SUB, LOCATION)
        for key, value in [("image", "other"), ("source_sha", "c" * 40), ("location", "other"),
                           ("subscription", "other"), ("execution", "")]:
            with self.subTest(key=key), self.assertRaises(ValueError):
                backend.validate_money_receipt(TARGET, run, {**receipt, key: value}, "456", GROUP, SUB, LOCATION)
        for key, value in [("conclusion", "failure"), ("head_branch", "feature"), ("path", "other.yml")]:
            with self.subTest(key=key), self.assertRaises(ValueError):
                backend.validate_money_receipt(TARGET, {**run, key: value}, receipt, "456", GROUP, SUB, LOCATION)
