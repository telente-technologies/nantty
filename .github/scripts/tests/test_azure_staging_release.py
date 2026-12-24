import importlib.util
from pathlib import Path
import unittest
from unittest.mock import patch

spec = importlib.util.spec_from_file_location("release", Path(__file__).resolve().parents[1] / "azure-staging-release.py")
release = importlib.util.module_from_spec(spec)
spec.loader.exec_module(release)
SHA = "a" * 40


class ReleaseTests(unittest.TestCase):
    def test_publication_must_be_successful_main_push(self):
        run = {"id": 123, "event": "push", "head_branch": "main", "head_sha": SHA,
               "status": "completed", "conclusion": "success", "path": release.WORKFLOW,
               "repository": {"full_name": release.REPOSITORY},
               "head_repository": {"full_name": release.REPOSITORY}}
        release.validate_run(run, 123, SHA)
        release.validate_run({**run, "event": "workflow_dispatch"}, 123, SHA)
        for key, value in [("event", "pull_request"), ("head_branch", "feature"),
                           ("path", "other.yml"), ("conclusion", "failure"), ("head_sha", "b" * 40)]:
            with self.subTest(key=key), self.assertRaises(ValueError):
                release.validate_run({**run, key: value}, 123, SHA)

    def test_provenance_accepts_only_named_release_workflow(self):
        target = {"publish_run_id": 123, "source_sha": SHA, "image": "image"}
        run = {"id": 123, "event": "push", "head_branch": "main", "head_sha": SHA,
               "status": "completed", "conclusion": "success", "path": release.WORKFLOW,
               "repository": {"full_name": release.REPOSITORY},
               "head_repository": {"full_name": release.REPOSITORY}}
        manifest = {"app": "web", "source_sha": SHA, "image": "image"}
        release.web.validate_provenance("web", target, run, manifest)
        release.web.validate_provenance("web", target, {**run, "event": "workflow_dispatch"}, manifest)
        with self.assertRaises(ValueError):
            release.web.validate_provenance("web", target, {**run, "path": "other.yml"}, manifest)

    def test_money_never_uses_automatic_deployment(self):
        with patch.object(release, "ensure_head"), patch.object(release, "gh_json", return_value={}), \
                patch.object(release, "validate_run"), patch.object(release, "download",
                return_value={"config_digest": "digest"}):
            with self.assertRaisesRegex(ValueError, "No automatically deployable"):
                release.materialize({}, {"go-money": {}}, 123, SHA, "digest")

    def test_schema_changes_require_manual_review(self):
        with patch.object(release.subprocess, "run"), patch.object(release.subprocess, "check_output",
                return_value="services/go/modules/wallet/src/migrations/001.sql\n"):
            with self.assertRaisesRegex(ValueError, "Database changes"):
                release.check_schema("b" * 40, SHA)

    def test_coverage_identifies_missing_and_separately_deployed_targets(self):
        report = release.coverage({"webapp": {}}, {"go-money": {}, "go-identity": {}})
        self.assertEqual(report["web"]["configured"], ["webapp"])
        self.assertIn("admin", report["web"]["missing"])
        self.assertNotIn("webapp", report["web"]["missing"])
        self.assertIn("go-commerce", report["backend"]["missing"])
        self.assertEqual(report["backend"]["separate_migration_and_deployment"], ["go-money"])
        self.assertIn("desktop distribution", report["outside_release"])

    def test_resource_must_use_approved_container_environment(self):
        scope = {"group": "nantty-stg-apps", "subscription": "sub", "location": "swedencentral",
                 "dependencies": {"container_environment": "/approved/environment"}}
        target = {"web": {"webapp": {"name": "nantty-stg-webapp"}}, "backend": {}}
        resource = {"id": "/subscriptions/sub/resourceGroups/nantty-stg-apps/providers/Microsoft.App/containerApps/nantty-stg-webapp",
                    "location": "Sweden Central", "tags": {"environment": "staging"},
                    "properties": {"environmentId": "/approved/environment"}}
        with patch.object(release.web, "az", return_value=resource):
            release.check_resources(target, scope)
        resource["properties"]["environmentId"] = "/other/environment"
        with patch.object(release.web, "az", return_value=resource), self.assertRaises(ValueError):
            release.check_resources(target, scope)

    def test_configuration_digest_binds_scope_and_build_configuration(self):
        scope = {"group": "nantty-stg-apps"}
        original = release.config_digest({}, {}, {"key": "value"}, scope)
        self.assertNotEqual(original, release.config_digest({}, {}, {"key": "other"}, scope))
        self.assertNotEqual(original, release.config_digest({}, {}, {"key": "value"}, {"group": "other"}))
