import importlib.util
import json
from pathlib import Path
import unittest
from unittest.mock import patch

spec = importlib.util.spec_from_file_location(
    "staging", Path(__file__).resolve().parents[1] / "azure-web-staging.py")
staging = importlib.util.module_from_spec(spec)
spec.loader.exec_module(staging)


def target():
    return {"name": "nantty-stg-web", "image": "registry.example/web@sha256:" + "a" * 64,
            "health_url": "https://web.example/"}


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

        def fake_az(*args):
            calls.append(args)
            if args[:2] == ("containerapp", "show"):
                return {"properties": {
                    "template": {"containers": [{"probes": [{"type": "Readiness",
                        "httpGet": {"path": "/", "port": 3000}}]}]},
                    "configuration": {"activeRevisionsMode": "Multiple",
                    "ingress": {"fqdn": "web.example", "targetPort": 3000,
                                "traffic": [{"weight": 100, "revisionName": "old"}]}}}}
            if args[:3] == ("containerapp", "revision", "list"):
                return []
            if args[:3] == ("containerapp", "revision", "show"):
                return {"properties": {"healthState": "Healthy"}}

        with patch.object(staging, "az", fake_az), patch.object(
                staging, "healthy", side_effect=[RuntimeError("unhealthy"), None]):
            with self.assertRaises(RuntimeError):
                staging.deploy({"web": target()}, "staging", "r123")
        self.assertTrue(any("old=100" in call for call in calls))

    def test_rejects_automatic_traffic(self):
        current = {"properties": {
            "template": {"containers": [{"probes": [{"type": "Readiness",
                "httpGet": {"path": "/", "port": 3000}}]}]},
            "configuration": {"activeRevisionsMode": "Multiple",
                "ingress": {"fqdn": "web.example", "targetPort": 3000,
                            "traffic": [{"weight": 100, "latestRevision": True}]}}}}
        with patch.object(staging, "az", return_value=current) as command:
            with self.assertRaises(ValueError):
                staging.deploy({"web": target()}, "staging", "r123")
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
