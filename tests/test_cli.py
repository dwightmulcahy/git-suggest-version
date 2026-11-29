import json
import os
import subprocess
import tempfile
import unittest
import uuid
from pathlib import Path

SCRIPT = Path(__file__).resolve().parents[1] / "git-suggest-version"


class CLI(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.git("init", "-q")
        self.git("config", "user.name", "Test")
        self.git("config", "user.email", "test@example.invalid")
        self.git("config", "commit.gpgsign", "false")
        self.git("config", "tag.gpgsign", "false")
        self.commit("chore: initial")
        self.git("tag", "v1.2.3")

    def git(self, *args):
        return subprocess.check_output(
            ["git", *args], cwd=self.tmp.name, text=True
        ).strip()

    def commit(self, subject, *body):
        self.git("commit", "--allow-empty", "-qm", subject, *body)

    def run_cli(self, *args, answer="", env=None):
        command = ["bash", str(SCRIPT), *args]
        coverage = os.environ.get("CLI_KCOV_DIR")
        if coverage:
            command = [
                "kcov", "--include-pattern=" + str(SCRIPT),
                str(Path(coverage) / uuid.uuid4().hex),
                str(SCRIPT), *args,
            ]
        return subprocess.run(
            command, cwd=self.tmp.name, input=answer, text=True,
            capture_output=True, timeout=60, env=env,
        )

    def cli(self, *args, answer=""):
        result = self.run_cli(*args, answer=answer)
        self.assertEqual(result.returncode, 0, result.stderr)
        return result.stdout.strip()

    def test_help_and_unknown(self):
        self.assertIn("Usage:", self.cli("--help"))
        self.assertIn("Usage:", self.cli("-h"))
        result = self.run_cli("--unknown")
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("Unknown argument", result.stderr)

    def test_already_tagged(self):
        self.assertEqual(self.cli("--tag-only"), "v1.2.3")
        self.assertEqual(json.loads(self.cli("--json"))["status"], "already_tagged")
        self.assertIn("already tagged", self.cli())
        self.cli("-c")
        self.assertEqual(self.git("tag"), "v1.2.3")

    def test_minor(self):
        self.commit("feat: new")
        self.assertEqual(self.cli("--tag-only"), "v1.3.0")
        self.assertIn("minor bump", self.cli())

    def test_patch(self):
        self.commit('fix: "bug"')
        data = json.loads(self.cli("--json"))
        self.assertEqual(data["suggested"], "v1.2.4")
        self.assertIn('"bug"', data["reason"])

    def test_major(self):
        self.commit("feat(api)!: change")
        self.assertEqual(self.cli("--tag-only"), "v2.0.0")

    def test_breaking_footer(self):
        self.commit("chore: change", "-m", "BREAKING CHANGE: incompatible")
        self.assertEqual(self.cli("--tag-only"), "v2.0.0")

    def test_maintenance(self):
        self.commit("docs: update")
        self.assertEqual(self.cli("--tag-only"), "v1.2.4")

    def test_initial_release(self):
        self.git("tag", "-d", "v1.2.3")
        self.assertEqual(self.cli("--tag-only"), "v0.1.0")

    def test_unprefixed(self):
        self.git("tag", "-d", "v1.2.3")
        self.git("tag", "1.2.3")
        self.commit("fix: bug")
        self.assertEqual(self.cli("--tag-only"), "1.2.4")

    def test_invalid_tag(self):
        self.git("tag", "-d", "v1.2.3")
        self.git("tag", "invalid")
        self.commit("fix: bug")
        result = self.run_cli()
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("not a valid semver", result.stderr)

    def test_empty_repository(self):
        self.git("checkout", "--orphan", "empty")
        self.assertEqual(self.cli("--tag-only"), "v1.2.3")
        self.assertEqual(json.loads(self.cli("--json"))["status"], "no_commits")
        self.assertIn("No new commits", self.cli())

    def test_create_yes(self):
        self.commit("fix: bug")
        self.assertIn("Successfully created", self.cli("-c", answer="y"))
        self.assertEqual(self.git("cat-file", "-t", "v1.2.4"), "tag")
        self.assertEqual(self.git("rev-list", "-n", "1", "v1.2.4"), self.git("rev-parse", "HEAD"))

    def test_create_no(self):
        self.commit("fix: bug")
        self.assertIn("Skipped", self.cli("--create", answer="n"))
        self.assertEqual(self.git("tag"), "v1.2.3")

    def test_default_does_not_create(self):
        self.commit("fix: bug")
        self.cli()
        self.cli("--json")
        self.cli("--tag-only")
        self.assertEqual(self.git("tag"), "v1.2.3")


    def test_yes(self):
        self.commit("fix: bug")
        result = self.run_cli("-y")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertIn("Successfully created", result.stderr)
        self.assertEqual(self.git("cat-file", "-t", "v1.2.4"), "tag")

    def test_yes_json(self):
        self.commit("fix: bug")
        result = self.run_cli("--yes", "--json")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(json.loads(result.stdout)["suggested"], "v1.2.4")
        self.assertEqual(self.git("cat-file", "-t", "v1.2.4"), "tag")

    def test_yes_tag_only(self):
        self.commit("fix: bug")
        self.assertEqual(self.cli("--yes", "--tag-only"), "v1.2.4")
        self.assertEqual(self.git("cat-file", "-t", "v1.2.4"), "tag")

    def test_eof(self):
        self.commit("fix: bug")
        self.assertIn("Skipped", self.cli("-c"))
        self.assertEqual(self.git("tag"), "v1.2.3")

    def test_create_machine_output(self):
        self.commit("fix: bug")
        self.assertEqual(self.cli("-c", "--tag-only"), "v1.2.4")
        self.assertEqual(self.git("tag"), "v1.2.3")

    def test_yes_already_tagged(self):
        self.cli("--yes")
        self.assertEqual(self.git("tag"), "v1.2.3")


if __name__ == "__main__":
    unittest.main()
