import os
import subprocess
import tempfile
import unittest
from pathlib import Path
import json

SCRIPT = Path(__file__).resolve().parents[1] / "git-suggest-version"

class CLI(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.git("init", "-q")
        self.git("config", "user.name", "Test")
        self.git("config", "user.email", "test@example.invalid")
        self.git("commit", "--allow-empty", "-qm", "chore: initial")
        self.git("tag", "v1.2.3")

    def git(self, *args):
        return subprocess.check_output(["git", *args], cwd=self.tmp.name, text=True).strip()

    def cli(self, *args):
        return subprocess.check_output(["bash", str(SCRIPT), *args], cwd=self.tmp.name, text=True).strip()

    def test_already_tagged(self):
        self.assertEqual(self.cli("--tag-only"), "v1.2.3")

    def test_minor(self):
        self.git("commit", "--allow-empty", "-qm", "feat: new")
        self.assertEqual(self.cli("--tag-only"), "v1.3.0")

    def test_patch(self):
        self.git("commit", "--allow-empty", "-qm", "fix: bug")
        self.assertEqual(json.loads(self.cli("--json"))["suggested"], "v1.2.4")

    def test_major(self):
        self.git("commit", "--allow-empty", "-qm", "feat(api)!: change")
        self.assertEqual(self.cli("--tag-only"), "v2.0.0")
