import importlib.util
from pathlib import Path
import unittest

spec = importlib.util.spec_from_file_location("publish", Path(__file__).with_name("publish.py"))
publish = importlib.util.module_from_spec(spec)
spec.loader.exec_module(publish)


class PublishConfigurationTests(unittest.TestCase):
    def test_required_origins(self):
        for app, keys in publish.REQUIRED.items():
            with self.subTest(app=app):
                with self.assertRaises(ValueError):
                    publish.build_args({}, app)
                config = {key: "https://example.test" for key in keys}
                self.assertEqual(len(publish.build_args(config, app)), len(keys) * 2)

    def test_list_origins(self):
        args = publish.build_args({"NEXT_PUBLIC_ADS_CHECKOUT_HOSTS": "https://a.test, https://b.test"}, "ads")
        self.assertEqual(len(args), 2)
        with self.assertRaises(ValueError):
            publish.build_args({"NEXT_PUBLIC_ADS_CHECKOUT_HOSTS": "https://a.test, http://b.test"}, "ads")

    def test_rejects_secrets_and_unknown_apps(self):
        for config, app in [({"SECRET": "value"}, "web"), ({}, "unknown"),
                            ({"NEXT_PUBLIC_API_URL": "https://user:pass@example.test"}, "web")]:
            with self.subTest(app=app), self.assertRaises(ValueError):
                publish.build_args(config, app)
