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


images = load("backend_images", "azure-backend-images.py")
staging = load("backend_staging", "azure-backend-staging.py")
SUBSCRIPTION = "12345678-1234-1234-1234-123456789abc"


def target(service="go-identity"):
    spec = staging.SERVICES[service]
    return {"name": spec["name"],
            "image": f"ghcr.io/telente-technologies/nantty-{service}@sha256:" + "a" * 64,
            "health_url": "https://identity.example" + spec["health_path"],
            "publish_run_id": 123, "source_sha": "b" * 40}


class BackendStagingTests(unittest.TestCase):
    def test_manifest_and_selection(self):
        images.validate()
        self.assertEqual(set(images.select("all")), set(staging.SERVICES))
        self.assertEqual(images.select("go-identity"), ["go-identity"])
        with self.assertRaises(ValueError):
            images.select("../../other")

    def test_target_identity_and_source_are_required(self):
        item = target()
        self.assertIn("go-identity", staging.shared.configuration(json.dumps({"go-identity": item})))
        for key, value in [("name", "nantty-prod-identity"), ("source_sha", "main"),
                           ("health_url", "https://identity.example/healthz"), ("publish_run_id", 0)]:
            with self.subTest(key=key), self.assertRaises(ValueError):
                staging.shared.configuration(json.dumps({"go-identity": {**item, key: value}}))

    def test_provenance_rejects_other_workflow_or_source(self):
        item = target()
        run = {"id": 123, "event": "workflow_dispatch", "head_branch": "main",
               "status": "completed", "conclusion": "success", "head_sha": "b" * 40,
               "repository": {"full_name": staging.shared.REPOSITORY},
               "head_repository": {"full_name": staging.shared.REPOSITORY},
               "path": staging.shared.PUBLISH_WORKFLOW}
        manifest = {"app": "go-identity", "source_sha": "b" * 40, "image": item["image"]}
        staging.shared.validate_provenance("go-identity", item, run, manifest)
        for key, value in [("path", "other.yml"), ("head_branch", "feature"),
                           ("head_sha", "c" * 40), ("conclusion", "failure")]:
            with self.subTest(key=key), self.assertRaises(ValueError):
                staging.shared.validate_provenance("go-identity", item, {**run, key: value}, manifest)

    def test_revision_must_use_approved_digest(self):
        response = {"properties": {"template": {"containers": [{"image": "other"}]}}}
        with patch.object(staging.shared, "wait_revision"), patch.object(staging.shared, "az", return_value=response):
            with self.assertRaises(ValueError):
                staging.verify_revision([], "revision", target()["image"])

    def test_preflight_finishes_before_any_update(self):
        plan = (["--name", "example"], "old", "new", "go-identity", target())
        with patch.object(staging.shared, "prepare_target", side_effect=[plan, ValueError("invalid")]):
            with patch.object(staging.shared, "az") as command:
                with self.assertRaises(ValueError):
                    staging.deploy({"go-identity": target(), "go-money": target("go-money")},
                                   "staging", SUBSCRIPTION, "r123")
                command.assert_not_called()

    def test_failed_revision_restores_and_verifies_previous_traffic(self):
        plan = (["--name", "example"], "old", "new", "go-identity", target())
        with patch.object(staging.shared, "prepare_target", return_value=plan):
            with patch.object(staging.shared, "az") as command:
                with patch.object(staging, "verify_revision", side_effect=RuntimeError("unhealthy")):
                    with patch.object(staging.shared, "wait_revision") as wait:
                        with patch.object(staging, "verify_traffic") as traffic, patch.object(staging, "healthy"):
                            with self.assertRaises(RuntimeError):
                                staging.deploy({"go-identity": target()}, "staging", SUBSCRIPTION, "r123")
                            self.assertTrue(any("old=100" in call.args for call in command.call_args_list))
                            wait.assert_called_once_with(["--name", "example"], "old")
                            traffic.assert_called_once_with(["--name", "example"], "old")

    def test_readiness_rejects_failed_or_redirected_responses(self):
        with patch.object(staging.urllib.request, "build_opener") as build, \
                patch.object(staging.time, "sleep") as sleep:
            build.return_value.open.side_effect = OSError("unavailable")
            with self.assertRaisesRegex(RuntimeError, "readiness"):
                staging.healthy("https://identity.example/readyz")
            self.assertEqual(build.return_value.open.call_count, 30)
            self.assertEqual(sleep.call_count, 29)
            handler = build.call_args.args[0]
            self.assertIsNone(handler.redirect_request(None, None, 302, "", {}, "https://other.example"))

    def test_readiness_failure_restores_previous_traffic(self):
        plan = (["--name", "example"], "old", "new", "go-identity", target())
        with patch.object(staging.shared, "prepare_target", return_value=plan), \
                patch.object(staging.shared, "az") as command, \
                patch.object(staging, "verify_revision"), \
                patch.object(staging, "verify_traffic"), \
                patch.object(staging.shared, "wait_revision"), \
                patch.object(staging, "healthy", side_effect=[RuntimeError("unready"), None]) as health:
            with self.assertRaisesRegex(RuntimeError, "unready"):
                staging.deploy({"go-identity": target()}, "staging", SUBSCRIPTION, "r123")
            self.assertTrue(any("old=100" in call.args for call in command.call_args_list))
            self.assertEqual(health.call_count, 2)

    def test_rejects_untrusted_registry_before_network_calls(self):
        item = {**target(), "image": "other.example/image@sha256:" + "a" * 64}
        with patch.object(staging.subprocess, "check_output") as command:
            with self.assertRaises(ValueError):
                staging.verify_images({"go-identity": item})
            command.assert_not_called()
