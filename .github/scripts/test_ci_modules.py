"""Tests for ci_modules.py on a small made-up repository: python3 -m unittest discover -s .github/scripts"""

import subprocess
import tempfile
import unittest
from pathlib import Path

from ci_modules import PREFIX, changed_files, plan

# go.mod folder -> folders it requires
GO_MODS = {
    "providers/flagd": [],
    "providers/flagd/e2e": ["providers/flagd", "tests/flagd"],
    "providers/flagd/tck": ["providers/flagd", "tools/tck"],
    "providers/flagd/testbed/launchpad": [],
    "providers/other": ["tools/tck"],
    "providers/other/tck": ["providers/other"],
    "providers/flag": [],
    "providers/plain": [],
    "providers/user": ["providers/other"],
    "tests/flagd": ["providers/flagd"],
    "tools/tck": [],
    "hooks/hook": [],
}
ALL = {"flagd", "other", "flag", "plain", "user", "tests/flagd", "tck", "hook"}


def write(path, text=""):
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(text)


def go_mod(folder, requires):
    # tests/flagd declares a major version that the module requiring it leaves out
    declared = PREFIX + folder + ("/v2" if folder == "tests/flagd" else "")
    lines = "".join(f"\t{PREFIX}{other} v1.2.3 // indirect\n" for other in requires)
    return f"module {declared}\n\ngo 1.26.0\n\nrequire (\n{lines})\n"


class PlanTest(unittest.TestCase):
    def setUp(self):
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        self.root = Path(directory.name)
        for folder, requires in GO_MODS.items():
            write(self.root / folder / "go.mod", go_mod(folder, requires))
        write(self.root / "providers/flagd/.tck-blocking")

    def jobs(self, changed):
        return {module["name"]: module for module in plan(self.root, changed)}

    def assert_runs(self, changed, names):
        self.assertEqual(set(self.jobs(changed)), set(names))

    def test_one_provider(self):
        self.assert_runs(["providers/plain/provider.go"], {"plain"})
        # a folder whose name starts like another one's is its own
        self.assert_runs(["providers/flag/a.go"], {"flag"})

    def test_a_module_others_depend_on(self):
        self.assert_runs(["providers/other/a.go"], {"other", "user"})
        self.assert_runs(["tools/tck/a.go"], {"tck", "flagd", "other", "user", "tests/flagd"})

    def test_submodules_belong_to_their_module(self):
        for path in ["providers/flagd/e2e/a_test.go", "providers/flagd/testbed", "providers/flagd/tck/a_test.go"]:
            with self.subTest(path):
                # tests/flagd requires flagd, and flagd's e2e requires tests/flagd
                self.assert_runs([path], {"flagd", "tests/flagd"})

    def test_a_changed_go_mod_or_go_sum_runs_all(self):
        for path in ["providers/plain/go.mod", "providers/plain/go.sum", "providers/flagd/e2e/go.mod"]:
            with self.subTest(path):
                self.assert_runs([path], ALL)

    def test_names_are_unique(self):
        jobs = self.jobs(None)
        self.assertEqual(set(jobs), ALL)
        self.assertEqual(jobs["flagd"]["dir"], "providers/flagd")
        self.assertEqual(jobs["tests/flagd"]["dir"], "tests/flagd")

    def test_tck_and_marker(self):
        jobs = self.jobs(None)
        of = lambda name: (jobs[name]["tck"], jobs[name]["tck-blocking"])
        self.assertEqual(of("flagd"), (True, True))
        self.assertEqual(of("other"), (True, False))
        self.assertEqual(of("plain"), (False, False))
        # the harness itself is no provider's suite
        self.assertEqual(of("tck"), (False, False))

    def test_no_tck_anywhere(self):
        for folder in ["providers/flagd/tck", "providers/other/tck"]:
            (self.root / folder / "go.mod").unlink()
        (self.root / "providers/flagd/.tck-blocking").unlink()
        self.assertFalse(any(job["tck"] for job in self.jobs(None).values()))

    def test_marker_without_a_tck_module_is_an_error(self):
        write(self.root / "providers/plain/.tck-blocking")
        with self.assertRaisesRegex(SystemExit, "providers/plain"):
            plan(self.root, ["README.md"])

    def test_shared_files(self):
        paths = ["Makefile", ".golangci.yaml", ".gitmodules", ".github/workflows/ci.yaml",
                 ".github/scripts/ci_modules.py", "providers/gone/a.go"]
        for path in paths:
            with self.subTest(path):
                self.assert_runs([path, "providers/plain/a.go"], ALL)

    def test_documentation_only(self):
        self.assert_runs(["README.md", "providers/flagd/README.md", "providers/flagd/CHANGELOG.md",
                          "providers/gcp/README.md", "LICENSE", "release-please-config.json"], set())

    def test_markdown_in_testdata_is_not_documentation(self):
        self.assert_runs(["providers/plain/testdata/a.md"], {"plain"})

    def test_hidden_folders_are_not_modules(self):
        write(self.root / ".worktrees/x/providers/new/go.mod", go_mod("providers/new", []))
        self.assert_runs(None, ALL)

    def test_no_modules_is_an_error(self):
        with tempfile.TemporaryDirectory() as empty, self.assertRaisesRegex(SystemExit, "no Go modules"):
            plan(Path(empty), None)

    def test_a_path_unfit_for_a_shell_is_an_error(self):
        write(self.root / "providers/a$(x)/go.mod", go_mod("providers/a", []))
        with self.assertRaisesRegex(SystemExit, "unexpected characters"):
            plan(self.root, None)

    def git(self, *arguments):
        identity = ["-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false"]
        subprocess.run(["git", "-C", self.root, *identity, *arguments], check=True, capture_output=True)

    def commit(self, path):
        write(self.root / path, path)
        self.git("add", "--all")
        self.git("commit", "-m", path)

    def test_compares_with_the_merge_base_of_the_base_branch(self):
        self.git("init")
        self.commit("first")
        self.git("checkout", "-b", "stack")
        self.commit("providers/other/below")
        self.git("update-ref", "refs/remotes/origin/stack", "HEAD")
        self.git("checkout", "-b", "change")
        self.commit("providers/plain/mine")
        self.git("checkout", "stack")
        self.commit("providers/flagd/later-on-base")
        self.git("update-ref", "refs/remotes/origin/stack", "HEAD")
        self.git("checkout", "change")
        self.assertEqual(changed_files(self.root, "pull_request", "stack"), ["providers/plain/mine"])

    def test_unknown_base_fails(self):
        self.git("init")
        self.commit("first")
        with self.assertRaises(subprocess.CalledProcessError):
            changed_files(self.root, "pull_request", "nowhere")

    def test_push_runs_all(self):
        self.assertIsNone(changed_files(self.root, "push", ""))
        self.assert_runs(None, ALL)

    def test_empty_diff_runs_all(self):
        self.assert_runs([], ALL)


if __name__ == "__main__":
    unittest.main()
