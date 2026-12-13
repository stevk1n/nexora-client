import json
from pathlib import Path
import tomllib
import unittest

from jsonschema import Draft202012Validator

ROOT = Path(__file__).resolve().parents[1]
PROFILE_FIXTURES = Path(__file__).parent / "fixtures/profiles"
AGENT_ROLES = {
    "architect", "automation_dev", "design", "innovation", "launcher_dev",
    "minecraft_dev", "performance", "qa", "release", "security",
}


def read_json(path):
    return json.loads(path.read_text(encoding="utf-8"))


class ProfileContractTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.schema = read_json(ROOT / "shared/profiles/profile.schema.json")
        cls.validator = Draft202012Validator(cls.schema)
        cls.competitive = read_json(PROFILE_FIXTURES / "competitive.json")
        cls.automation = read_json(PROFILE_FIXTURES / "automation.json")

    def test_schema_and_fixtures(self):
        Draft202012Validator.check_schema(self.schema)
        self.validator.validate(self.competitive)
        self.validator.validate(self.automation)
        self.validator.validate({**self.competitive, "kind": "standard", "name": "Café"})

    def test_profile_identity_does_not_depend_on_display_name(self):
        first = self.competitive
        second = {**self.automation, "name": first["name"]}
        self.validator.validate(second)
        self.assertNotEqual(first["id"], second["id"])

    def test_requires_every_profile_field(self):
        for field in self.competitive:
            with self.subTest(field=field):
                profile = self.competitive.copy()
                del profile[field]
                self.assertFalse(self.validator.is_valid(profile))

    def test_rejects_invalid_values(self):
        invalid_values = {
            "schemaVersion": [0, 2, True, "1"],
            "minecraftVersion": ["26.1", "26.1.3", None],
            "id": ["../outside", self.competitive["id"].upper(),
                   self.competitive["id"] + "\n"],
            "name": [
                "", " \t", "Control\ncharacter", "a" * 65,
                "\u0085", "\ufeff", "\u200b", "\u00a0\u2002",
            ],
            "loader": ["quilt", None],
            "kind": ["unknown", True],
        }
        for field, values in invalid_values.items():
            for value in values:
                with self.subTest(field=field, value=value):
                    self.assertFalse(self.validator.is_valid({
                        **self.competitive, field: value,
                    }))

    def test_rejects_paths_and_permission_overrides(self):
        for field in ("gameDir", "accessToken", "automationAllowed"):
            with self.subTest(field=field):
                self.assertFalse(self.validator.is_valid({
                    **self.competitive, field: True,
                }))


class AgentConfigurationTests(unittest.TestCase):
    def test_specialist_definitions(self):
        paths = list((ROOT / ".codex/agents").glob("*.toml"))
        self.assertEqual({path.stem for path in paths}, AGENT_ROLES)
        for path in paths:
            with self.subTest(role=path.stem), path.open("rb") as file:
                role = tomllib.load(file)
                self.assertEqual(role["name"], path.stem)
                for field in ("description", "developer_instructions"):
                    self.assertIsInstance(role[field], str)
                    self.assertTrue(role[field].strip())

    def test_concurrency_cap(self):
        with (ROOT / ".codex/config.toml").open("rb") as file:
            self.assertEqual(
                tomllib.load(file)["agents"]["max_concurrent_threads_per_session"], 4,
            )


if __name__ == "__main__":
    unittest.main()
