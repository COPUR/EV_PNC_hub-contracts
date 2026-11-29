"""Comprehensive contract-bundle verification for EV_PNC_hub-contracts."""

import hashlib
import json
import re
import unittest
from pathlib import Path

import yaml

ROOT = Path(__file__).resolve().parent.parent
SOURCES = ROOT / "_sources"
PROFILES = ROOT / "profiles"
SPECS = ROOT / "specs"
SHA_RE = re.compile(r"^[0-9a-f]{40}$")
CODE_RE = re.compile(r"^\d{3}$")
EXPECTED_DECISION_REASONS = {
    "TOKEN_UNKNOWN",
    "TOKEN_INVALID",
    "NO_GRANT",
    "GRANT_REVOKED",
    "OPERATOR_BLOCKED",
    "OPERATOR_NOT_ALLOWED",
    "PRICE_OVER_THRESHOLD",
    "PAYMENT_UNAVAILABLE",
    "LOCATION_NOT_REFERENCED",
    "OTHER",
}


class HubContractsTest(unittest.TestCase):
    def test_sha256sums_match_all_vendor_sources(self):
        sums_path = SOURCES / "SHA256SUMS"
        self.assertTrue(sums_path.is_file(), "missing _sources/SHA256SUMS")
        recorded: dict[str, str] = {}
        for line in sums_path.read_text(encoding="utf-8").splitlines():
            line = line.strip()
            if not line:
                continue
            digest, filename = line.split(None, 1)
            self.assertRegex(digest, r"^[0-9a-f]{64}$", f"invalid sha256 in {line}")
            recorded[filename.strip()] = digest

        actual_files = {
            p.name
            for p in SOURCES.iterdir()
            if p.is_file() and p.suffix in (".yaml", ".json") and p.name != "pins.json"
        }
        self.assertEqual(actual_files, set(recorded.keys()))
        for name, expected_digest in recorded.items():
            actual_digest = hashlib.sha256((SOURCES / name).read_bytes()).hexdigest()
            self.assertEqual(expected_digest, actual_digest, f"SHA256 mismatch for {name}")

    def test_pins_json_is_valid_with_full_shas(self):
        pins_doc = json.loads((SOURCES / "pins.json").read_text(encoding="utf-8"))
        pins = pins_doc.get("pins", {})
        self.assertEqual(
            {"oicp-emp-2.3-api-doc", "oicp-cpo-2.3-api-doc", "opcp"},
            set(pins.keys()),
        )
        for repo, sha in pins.items():
            self.assertRegex(sha, SHA_RE, f"pin for {repo} is not a 40-char SHA")

    def test_all_yaml_and_json_specs_and_profiles_parse(self):
        json_specs = sorted(SOURCES.glob("*.json"))
        self.assertGreaterEqual(len(json_specs), 7)
        for p in json_specs:
            doc = json.loads(p.read_text(encoding="utf-8"))
            self.assertIsInstance(doc, dict, p.name)
            if p.name != "pins.json":
                self.assertIn("openapi", doc, p.name)

        yaml_files = sorted(list(SOURCES.glob("*.yaml")) + list(PROFILES.glob("*.yaml")))
        self.assertGreaterEqual(len(yaml_files), 10)
        for p in yaml_files:
            doc = yaml.safe_load(p.read_text(encoding="utf-8"))
            self.assertIsInstance(doc, dict, str(p.relative_to(ROOT)))

    def test_hubject_statuscode_mapping_covers_reasons_and_official_codes(self):
        emp_spec = yaml.safe_load((SOURCES / "hubject-oicp-2.3-emp.openapi.yaml").read_text(encoding="utf-8"))
        op = emp_spec["paths"]["/charging/v21/operators/{operatorID}/authorize/start"]["post"]
        desc = op["responses"]["200"]["content"]["application/json"]["schema"]["properties"]["StatusCode"]["properties"]["Code"]["description"]
        official = set(re.findall(r"\|\s*(\d{3})\s*\|", desc))

        mapping = yaml.safe_load((PROFILES / "hubject-authorize-statuscode.mapping.yaml").read_text(encoding="utf-8"))
        self.assertRegex(str(mapping["allowed"]), CODE_RE)
        self.assertIn(str(mapping["allowed"]), official)
        self.assertEqual(EXPECTED_DECISION_REASONS, set(mapping["by_reason"].keys()))
        for reason, val in mapping["by_reason"].items():
            codes = val.values() if isinstance(val, dict) else [val]
            for c in codes:
                self.assertRegex(str(c), CODE_RE, f"bad code for {reason}")
                self.assertIn(str(c), official, f"unofficial code {c} for {reason}")
        for key, code in mapping["fallback"].items():
            self.assertRegex(str(code), CODE_RE, f"bad fallback code for {key}")
            self.assertIn(str(code), official, f"unofficial fallback code {code}")

    def test_gherkin_feature_files_are_well_formed_and_tagged_to_declared_reqs(self):
        declared = set()
        for spec_md in SPECS.glob("*/spec.md"):
            declared |= set(re.findall(r"^### (RH-[A-Z-]+-\d+)", spec_md.read_text(encoding="utf-8"), re.M))
        self.assertGreater(len(declared), 50)

        features = sorted(SPECS.glob("*/acceptance/*.feature"))
        self.assertGreaterEqual(len(features), 20)
        for feat in features:
            lines = feat.read_text(encoding="utf-8").splitlines()
            non_empty = [ln.strip() for ln in lines if ln.strip() and not ln.strip().startswith("#")]
            first_non_tag = next((ln for ln in non_empty if not ln.startswith("@")), "")
            self.assertTrue(
                first_non_tag.startswith(("Feature:", "Scenario:", "Scenario Outline:", "Background:")),
                f"{feat.relative_to(ROOT)} must start with a Gherkin header or Scenario",
            )
            has_scenario = any(
                ln.startswith("Scenario:") or ln.startswith("Scenario Outline:")
                for ln in non_empty
            )
            self.assertTrue(has_scenario, f"{feat.relative_to(ROOT)} has no Scenario")
            has_step = any(
                ln.startswith(("Given ", "When ", "Then ", "And ", "But "))
                for ln in non_empty
            )
            self.assertTrue(has_step, f"{feat.relative_to(ROOT)} has no Gherkin steps")
            for req in re.findall(r"@(RH-[A-Z-]+-\d+)", "\n".join(lines)):
                self.assertIn(req, declared, f"undeclared requirement tag @{req} in {feat.name}")


if __name__ == "__main__":
    unittest.main()
