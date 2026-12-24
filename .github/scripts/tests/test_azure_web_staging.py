import importlib.util
import json
from pathlib import Path
import unittest
from unittest.mock import patch

spec = importlib.util.spec_from_file_location(
    "staging", Path(__file__).resolve().parents[1] / "azure-web-staging.py")
staging = importlib.util.module_from_spec(spec)
spec.loader.exec_module(staging)


SUBSCRIPTION = "12345678-1234-1234-1234-123456789abc"


def target():
    return {"name": "nantty-stg-web", "image": "registry.example/web@sha256:" + "a" * 64,
            "health_url": "https://web.example/api/staging-health", "publish_run_id": 123, "source_sha": "b" * 40}


class ConfigurationTests(unittest.TestCase):
    def test_valid(self):
        self.assertIn("web", staging.configuration(json.dumps({"web": target()})))

    def test_rejects_mutable_images_and_untrusted_shapes(self):
        for key, value in [("image", "registry.example/web:latest"),
                           ("health_url", "http://web.example/"),
                           ("name", "../other")]:
            item = target()
            item[key] = value
            with self.assertRaises(ValueError):
                staging.configuration(json.dumps({"web": item}))
        for targets in [{}, {"unknown": target()}, {"web": target(), "seller": target()}]:
            with self.assertRaises(ValueError):
                staging.configuration(json.dumps(targets))

    def test_failure_restores_previous_traffic(self):
        calls = []
        traffic = ["old"]

        def fake_az(*args):
            calls.append(args)
            if args[:4] == ("containerapp", "ingress", "traffic", "set"):
                traffic[0] = next(value.split("=")[0] for value in args if value.endswith("=100"))
            if args[:2] == ("containerapp", "show"):
                return {"id": f"/subscriptions/{SUBSCRIPTION}/resourceGroups/staging/providers/Microsoft.App/containerApps/nantty-stg-web", "properties": {
                    "template": {"containers": [{"probes": [{"type": "Readiness",
                        "httpGet": {"path": "/api/staging-health", "port": 3000}}]}]},
                    "configuration": {"activeRevisionsMode": "Multiple",
                    "ingress": {"fqdn": "web.example", "targetPort": 3000,
                                "traffic": [{"weight": 100, "revisionName": traffic[0]}]}}}}
            if args[:3] == ("containerapp", "revision", "list"):
                return []
            if args[:3] == ("containerapp", "revision", "show"):
                return {"properties": {"healthState": "Healthy", "template": {"containers": [{"image": target()["image"]}]}}}

        with patch.object(staging, "az", fake_az), patch.object(
                staging, "healthy", side_effect=[RuntimeError("unhealthy"), None]):
            with self.assertRaises(RuntimeError):
                staging.deploy({"web": target()}, "staging", SUBSCRIPTION, "r123")
        self.assertTrue(any("old=100" in call for call in calls))

    def test_rejects_automatic_traffic(self):
        current = {"id": f"/subscriptions/{SUBSCRIPTION}/resourceGroups/staging/providers/Microsoft.App/containerApps/nantty-stg-web", "properties": {
            "template": {"containers": [{"probes": [{"type": "Readiness",
                "httpGet": {"path": "/api/staging-health", "port": 3000}}]}]},
            "configuration": {"activeRevisionsMode": "Multiple",
                "ingress": {"fqdn": "web.example", "targetPort": 3000,
                            "traffic": [{"weight": 100, "latestRevision": True}]}}}}
        with patch.object(staging, "az", return_value=current) as command:
            with self.assertRaises(ValueError):
                staging.deploy({"web": target()}, "staging", SUBSCRIPTION, "r123")
            self.assertEqual(command.call_count, 1)

    def test_unpublished_image_fails_preflight(self):
        item = target()
        item["image"] = "ghcr.io/telente-technologies/nantty-web@sha256:" + "a" * 64
        with patch.object(staging.subprocess, "run", side_effect=RuntimeError("missing")):
            with self.assertRaises(RuntimeError):
                staging.verify_published_images({"web": item})

    def test_other_registries_fail_preflight(self):
        with self.assertRaises(ValueError):
            staging.verify_published_images({"web": target()})

    def test_rejects_wrong_package_and_mutable_tags(self):
        for image in [
            "ghcr.io/other/nantty-web@sha256:" + "a" * 64,
            "ghcr.io/telente-technologies/nantty-studio@sha256:" + "a" * 64,
            "ghcr.io/telente-technologies/nantty-web:latest",
            "ghcr.io/telente-technologies/nantty-web@sha256:abc",
        ]:
            with self.subTest(image=image), patch.object(staging.subprocess, "run") as command:
                with self.assertRaises(ValueError):
                    staging.verify_published_images({"web": {**target(), "image": image}})
                command.assert_not_called()

    def test_provenance_requires_successful_main_publisher(self):
        item = target()
        item["image"] = "ghcr.io/telente-technologies/nantty-web@sha256:" + "a" * 64
        sha = "b" * 40
        run = {"id": 123, "event": "workflow_dispatch", "head_branch": "main",
               "status": "completed", "conclusion": "success", "head_sha": sha,
               "repository": {"full_name": staging.REPOSITORY},
               "head_repository": {"full_name": staging.REPOSITORY},
               "path": staging.PUBLISH_WORKFLOW}
        manifest = {"app": "web", "source_sha": sha, "image": item["image"]}
        staging.validate_provenance("web", item, run, manifest)
        for key, value in [("head_branch", "feature"), ("conclusion", "failure"),
                           ("event", "pull_request"), ("path", "other.yml"),
                           ("head_sha", "c" * 40), ("id", 456)]:
            with self.subTest(key=key), self.assertRaises(ValueError):
                staging.validate_provenance("web", item, {**run, key: value}, manifest)
        with self.assertRaises(ValueError):
            staging.validate_provenance("web", item, run, {**manifest, "image": "other"})

    def test_requires_valid_publish_run_id(self):
        for value in [None, 0, -1, "123", True]:
            with self.subTest(value=value), self.assertRaises(ValueError):
                staging.configuration(json.dumps({"web": {**target(), "publish_run_id": value}}))

    def test_rejects_wrong_subscription_before_update(self):
        current = {"id": "/subscriptions/other/resourceGroups/staging/providers/Microsoft.App/containerApps/nantty-stg-web"}
        with patch.object(staging, "az", return_value=current) as command:
            with self.assertRaises(ValueError):
                staging.deploy({"web": target()}, "staging", SUBSCRIPTION, "r123")
            self.assertEqual(command.call_count, 1)

    def test_all_targets_are_preflighted_before_updates(self):
        first = (["--name", "nantty-stg-web"], "old", "new", "web", target())
        with patch.object(staging, "prepare_target", side_effect=[first, ValueError("second target unavailable")]) as prepare:
            with patch.object(staging, "az") as command:
                with self.assertRaises(ValueError):
                    staging.deploy({"web": target(), "webapp": target()}, "staging", SUBSCRIPTION, "r123")
                self.assertEqual(prepare.call_count, 2)
                command.assert_not_called()

    def test_rejects_mismatched_source_sha(self):
        item = target()
        item["image"] = "ghcr.io/telente-technologies/nantty-web@sha256:" + "a" * 64
        run = {"id": 123, "event": "workflow_dispatch", "head_branch": "main",
               "status": "completed", "conclusion": "success", "head_sha": "c" * 40,
               "repository": {"full_name": staging.REPOSITORY},
               "head_repository": {"full_name": staging.REPOSITORY},
               "path": staging.PUBLISH_WORKFLOW}
        manifest = {"app": "web", "source_sha": "c" * 40, "image": item["image"]}
        with self.assertRaises(ValueError):
            staging.validate_provenance("web", item, run, manifest)

    def test_health_rejects_an_old_build(self):
        from unittest.mock import MagicMock
        response = MagicMock()
        response.__enter__.return_value = response
        response.status = 200
        response.read.return_value = json.dumps({"status": "ok", "app": "web", "source_sha": "c" * 40}).encode()
        opener = MagicMock()
        opener.open.return_value = response
        with patch.object(staging.urllib.request, "build_opener", return_value=opener), patch.object(staging.time, "sleep"):
            with self.assertRaises(RuntimeError):
                staging.healthy("https://web.example/api/staging-health", "web", "b" * 40)

class ReleaseVerificationTests(unittest.TestCase):
    def test_rejects_wrong_revision_image(self):
        revision = {"properties": {"template": {"containers": [{"image": "wrong"}]}}}
        with patch.object(staging, "wait_revision"), patch.object(staging, "az", return_value=revision):
            with self.assertRaisesRegex(ValueError, "revision image"):
                staging.verify_revision([], "revision", target()["image"])

    def test_rejects_split_or_automatic_traffic(self):
        for traffic in [[{"weight": 100, "latestRevision": True}],
                        [{"weight": 50, "revisionName": "revision"}, {"weight": 50, "revisionName": "old"}],
                        [{"weight": 100, "revisionName": "old"}]]:
            response = {"properties": {"configuration": {"ingress": {"traffic": traffic}}}}
            with self.subTest(traffic=traffic), patch.object(staging, "az", return_value=response):
                with self.assertRaisesRegex(ValueError, "ingress traffic"):
                    staging.verify_traffic([], "revision")
