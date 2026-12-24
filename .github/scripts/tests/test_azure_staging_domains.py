import importlib.util
import json
from pathlib import Path
import unittest
from unittest.mock import patch

spec = importlib.util.spec_from_file_location("domains", Path(__file__).resolve().parents[1] / "azure-staging-domains.py")
domains = importlib.util.module_from_spec(spec)
spec.loader.exec_module(domains)
SUB = "12345678-1234-1234-1234-123456789abc"
GROUP = "nantty-stg-apps"
ZONE = "a" * 32
HOST = "app.staging.nantty.com"
LOCATION = "swedencentral"


class DomainTests(unittest.TestCase):
    def test_rejects_production_and_private_targets(self):
        self.assertEqual(domains.validate_targets(json.dumps({"webapp": HOST}), GROUP, SUB, LOCATION, ZONE),
                         {"webapp": HOST})
        for target in [{"webapp": "nantty.com"}, {"go-money": HOST}, {"web": HOST, "webapp": HOST},
                       {"web": "staging.nantty.com.attacker.example"}]:
            with self.subTest(target=target), self.assertRaises(ValueError):
                domains.validate_targets(json.dumps(target), GROUP, SUB, LOCATION, ZONE)
        with self.assertRaises(ValueError):
            domains.validate_targets(json.dumps({"web": HOST}), "production", SUB, LOCATION, ZONE)

    def test_create_only_and_no_proxy(self):
        cname, txt = domains.desired_records(HOST, "app.example.azurecontainerapps.io", "a" * 32)
        self.assertTrue(domains.needs_create([], cname))
        self.assertFalse(domains.needs_create([cname], cname))
        self.assertFalse(domains.needs_create([txt], txt))
        for record in [{**cname, "content": "other.example"}, {**cname, "proxied": True},
                       {**cname, "type": "A"}]:
            with self.assertRaises(ValueError):
                domains.needs_create([record], cname)
        with self.assertRaises(ValueError):
            domains.needs_create([txt, txt], txt)

    def test_plan_digest_binds_zone_and_scope(self):
        plans = [{"host": HOST}]
        first = domains.fingerprint(plans, ZONE, GROUP, SUB, LOCATION)
        self.assertNotEqual(first, domains.fingerprint(plans, "b" * 32, GROUP, SUB, LOCATION))
        self.assertNotEqual(first, domains.fingerprint(plans, ZONE, GROUP, "other", LOCATION))

    def test_apply_rechecks_all_records_before_writing(self):
        record = {"type": "CNAME", "name": HOST, "content": "app.example.azurecontainerapps.io",
                  "ttl": 600, "proxied": False}
        plans = [{"records": [(record, True)]}]
        with patch.object(domains, "lookup", return_value=[record]), patch.object(domains, "cf") as cf:
            with self.assertRaises(ValueError):
                domains.apply(plans, ZONE, "token", GROUP, SUB)
            cf.assert_not_called()
