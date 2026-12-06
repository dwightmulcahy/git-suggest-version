import json
import os
import pty
import errno
import subprocess
import tempfile
import unittest
import uuid
from pathlib import Path

SCRIPT = Path(__file__).resolve().parents[1] / "git-suggest-version"
NATIVE = os.environ.get("GSV_NATIVE_BINARY")

def executable(*args):
    return [NATIVE, *args] if NATIVE else ["bash", str(SCRIPT), *args]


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

    def command(self, *args):
        command = executable(*args)
        coverage = os.environ.get("CLI_KCOV_DIR")
        if coverage:
            command = [
                "kcov", "--include-pattern=" + str(SCRIPT),
                str(Path(coverage) / uuid.uuid4().hex),
                str(SCRIPT), *args,
            ]
        return command

    def run_cli(self, *args, answer="", env=None):
        return subprocess.run(
            self.command(*args), cwd=self.tmp.name, input=answer, text=True,
            capture_output=True, timeout=60, env=env,
        )

    def cli(self, *args, answer=""):
        result = self.run_cli(*args, answer=answer)
        self.assertEqual(result.returncode, 0, result.stderr)
        return result.stdout.strip()

    def test_tool_version(self):
        self.assertEqual(self.cli("--version"), "git-suggest-version development")
        self.assertEqual(self.cli("-V"), "git-suggest-version development")
        self.assertEqual(self.cli("--yes", "--version"), "git-suggest-version development")
        self.assertEqual(self.git("tag"), "v1.2.3")
        with tempfile.TemporaryDirectory() as outside:
            result = subprocess.run(
                executable("--version"), cwd=outside,
                capture_output=True, text=True, check=True,
            )
            self.assertEqual(result.stdout.strip(), "git-suggest-version development")
            self.assertEqual(result.stderr, "")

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
        self.assertEqual(self.cli("--tag-only"), "v0.1.0")

    def test_empty_repository(self):
        self.git("checkout", "--orphan", "empty")
        self.assertEqual(self.cli("--tag-only"), "v0.0.0")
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


    def tty_cli(self, *args, no_color=None, term="xterm"):
        env = dict(os.environ, TERM=term)
        env.pop("NO_COLOR", None)
        if no_color is not None:
            env["NO_COLOR"] = no_color
        master, slave = pty.openpty()
        try:
            command = self.command(*args)
            if os.environ.get("CLI_KCOV_DIR"):
                # kcov captures stdout internally. Reattach the traced shell
                # to the real terminal from inside the instrumentation.
                wrapper = Path(self.tmp.name) / "tty-wrapper"
                wrapper.write_text(
                    '#!/usr/bin/env bash\n'
                    'terminal=$1; target=$2; shift 2\n'
                    'exec >"$terminal" 2>"$terminal"\n'
                    'source "$target" "$@"\n'
                )
                wrapper.chmod(0o755)
                command = command[:3] + [
                    str(wrapper), os.ttyname(slave), str(SCRIPT), *args
                ]
            with subprocess.Popen(
                command, cwd=self.tmp.name, env=env,
                stdin=subprocess.DEVNULL, stdout=slave, stderr=slave,
            ) as proc:
                os.close(slave)
                slave = None
                chunks = []
                while True:
                    try:
                        chunk = os.read(master, 4096)
                    except OSError as exc:
                        if exc.errno == errno.EIO:
                            break
                        raise
                    if not chunk:
                        break
                    chunks.append(chunk)
                self.assertEqual(proc.wait(timeout=60), 0)
                return b"".join(chunks).decode().replace("\r\n", "\n")
        finally:
            os.close(master)
            if slave is not None:
                os.close(slave)

    def test_color_tty(self):
        self.commit("feat: new")
        result = self.tty_cli()
        self.assertIn("\x1b[32m", result)
        self.assertIn("\x1b[33m", result)
        self.assertIn("v1.3.0", result)

    def test_major_color_tty(self):
        self.commit("feat!: incompatible")
        self.assertIn("\x1b[31m", self.tty_cli())

    def test_color_disabled(self):
        self.commit("fix: bug")
        self.assertNotIn("\x1b", self.cli())
        self.assertNotIn("\x1b", self.tty_cli("--no-color"))
        self.assertNotIn("\x1b", self.tty_cli(no_color="1"))
        self.assertNotIn("\x1b", self.tty_cli(term="dumb"))
        self.assertEqual(self.tty_cli("--tag-only").strip(), "v1.2.4")
        self.assertEqual(json.loads(self.tty_cli("--json"))["suggested"], "v1.2.4")


    def test_json_special_characters(self):
        subject = 'fix: "quoted" C:\\temp\\new\t café \x01 \x1b'
        self.commit(subject)
        expected = self.git("log", "-1", "--oneline")
        result = self.run_cli("--json")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(json.loads(result.stdout)["reason"], "Found fix -> " + expected)

    def test_json_quoted_tag(self):
        self.git("tag", "-d", "v1.2.3")
        self.git("tag", 'release"quoted')
        data = json.loads(self.cli("--json"))
        self.assertEqual(data["current"], "v0.0.0")
        self.assertEqual(data["suggested"], "v0.1.0")


    def test_unreachable_tag(self):
        original = self.git("rev-parse", "HEAD")
        self.git("checkout", "-b", "other")
        self.commit("feat: unrelated")
        self.git("tag", "v99.0.0")
        self.git("checkout", "--detach", original)
        self.commit("fix: local")
        self.assertEqual(self.cli("--tag-only"), "v1.2.4")

    def test_multiple_tags(self):
        for tag in ("v1.9.0", "2.0.0", "v2.0.0", "v01.9.0", "v99.0.0-rc.1", "zzz"):
            self.git("tag", tag)
        self.assertEqual(self.cli("--tag-only"), "v2.0.0")
        self.commit("fix: local")
        self.assertEqual(self.cli("--tag-only"), "v2.0.1")

    def test_mixed_prefix_versions(self):
        self.git("tag", "10.0.0")
        self.commit("fix: local")
        self.assertEqual(self.cli("--tag-only"), "10.0.1")

    def test_nonversion_head(self):
        self.commit("fix: local")
        self.git("tag", "snapshot")
        self.assertEqual(self.cli("--tag-only"), "v1.2.4")


    def test_manual_bump_overrides(self):
        self.commit("feat!: incompatible")
        for flags, bump, expected in (
            (("--major", "-M"), "major", "v2.0.0"),
            (("--minor", "-m"), "minor", "v1.3.0"),
            (("--patch", "-p"), "patch", "v1.2.4"),
        ):
            for flag in flags:
                with self.subTest(flag=flag):
                    self.assertEqual(self.cli(flag, "--tag-only"), expected)
                    data = json.loads(self.cli(flag, "--json"))
                    self.assertEqual(data["bump"], bump)
                    self.assertEqual(data["suggested"], expected)
                    self.assertEqual(data["reason"], f"Manual override: {bump} bump requested.")
        self.assertEqual(self.git("tag"), "v1.2.3")

    def test_manual_major_over_fix(self):
        self.commit("fix: bug")
        self.assertIn("v2.0.0 (major bump)", self.cli("--major"))

    def test_manual_bump_conflict(self):
        self.commit("fix: bug")
        for flags in (("-M", "--minor"), ("--patch", "-M"), ("-m", "-p")):
            with self.subTest(flags=flags):
                result = self.run_cli(*flags, "--yes")
                self.assertNotEqual(result.returncode, 0)
                self.assertIn("mutually exclusive", result.stderr)
                self.assertEqual(result.stdout, "")
        self.assertEqual(self.git("tag"), "v1.2.3")
        self.assertEqual(self.cli("--minor", "-m", "--tag-only"), "v1.3.0")

    def test_manual_initial_patch(self):
        self.git("tag", "-d", "v1.2.3")
        self.assertEqual(self.cli("--patch", "--tag-only"), "v0.0.1")
        self.assertEqual(self.cli("--tag-only"), "v0.1.0")

    def test_manual_unprefixed(self):
        self.git("tag", "-d", "v1.2.3")
        self.git("tag", "1.2.3")
        self.commit("fix: bug")
        self.assertEqual(self.cli("--major", "--tag-only"), "2.0.0")

    def test_manual_yes_json(self):
        self.commit("fix: bug")
        result = self.run_cli("--minor", "--yes", "--json")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(json.loads(result.stdout)["suggested"], "v1.3.0")
        self.assertIn("Successfully created", result.stderr)
        self.assertEqual(self.git("cat-file", "-t", "v1.3.0"), "tag")
        self.assertEqual(self.git("rev-list", "-n", "1", "v1.3.0"), self.git("rev-parse", "HEAD"))

    def test_manual_interactive_creation(self):
        self.commit("feat: new")
        self.assertIn("Successfully created", self.cli("--patch", "-c", answer="y"))
        self.assertEqual(self.git("cat-file", "-t", "v1.2.4"), "tag")

    def test_manual_already_tagged(self):
        data = json.loads(self.cli("--major", "--yes", "--json"))
        self.assertEqual(data["status"], "already_tagged")
        self.assertEqual(data["suggested"], "v1.2.3")
        self.assertEqual(self.git("tag"), "v1.2.3")

    def test_manual_empty_repository(self):
        self.git("checkout", "--orphan", "empty")
        data = json.loads(self.cli("--major", "--yes", "--json"))
        self.assertEqual(data["status"], "no_commits")
        self.assertEqual(self.git("tag"), "v1.2.3")


if __name__ == "__main__":
    unittest.main()
