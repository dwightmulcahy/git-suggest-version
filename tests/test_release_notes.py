import subprocess
import tempfile
import unittest
from pathlib import Path

SCRIPT = Path(__file__).resolve().parents[1] / "scripts" / "release_notes.py"


class ReleaseNotes(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.git("init", "-q")
        self.git("config", "user.name", "Test")
        self.git("config", "user.email", "test@example.invalid")
        self.git("config", "commit.gpgsign", "false")
        self.git("config", "tag.gpgsign", "false")
        self.commit("chore: initial")

    def git(self, *args):
        return subprocess.check_output(
            ["git", *args], cwd=self.tmp.name, text=True
        ).strip()

    def commit(self, subject):
        self.git("commit", "--allow-empty", "-qm", subject)

    def notes(self, tag):
        return subprocess.run(
            ["python3", str(SCRIPT), tag], cwd=self.tmp.name,
            capture_output=True, text=True, timeout=30,
        )

    def test_first_release(self):
        self.git("tag", "v0.1.0")
        result = self.notes("v0.1.0")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertIn("chore: initial", result.stdout)

    def test_incremental_release(self):
        self.git("tag", "1.2.3")
        self.commit("feat: new")
        self.git("tag", "v1.3.0")
        self.git("tag", "1.3.0")
        result = self.notes("v1.3.0")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertIn("feat: new", result.stdout)
        self.assertNotIn("chore: initial", result.stdout)

    def test_unreachable_and_unstable_tags(self):
        self.git("tag", "v1.0.0")
        base = self.git("rev-parse", "HEAD")
        self.git("checkout", "-b", "other")
        self.commit("feat: unrelated")
        self.git("tag", "v99.0.0")
        self.git("checkout", "--detach", base)
        self.commit("fix: local")
        self.git("tag", "v1.1.0-rc.1")
        self.git("tag", "v01.0.0")
        self.commit("fix: release")
        self.git("tag", "v1.1.0")
        result = self.notes("v1.1.0")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertIn("fix: local", result.stdout)
        self.assertIn("fix: release", result.stdout)
        self.assertNotIn("unrelated", result.stdout)

    def test_invalid_release_tag(self):
        self.git("tag", "v1.0.0-rc.1")
        result = self.notes("v1.0.0-rc.1")
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("stable SemVer", result.stderr)

    def test_missing_tag(self):
        self.assertNotEqual(self.notes("v1.0.0").returncode, 0)


if __name__ == "__main__":
    unittest.main()
