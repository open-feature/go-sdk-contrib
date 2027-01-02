#!/usr/bin/env python3
"""Decides which modules CI tests and lints.

    ci_modules.py            in CI: reads GITHUB_EVENT_NAME and GITHUB_BASE_REF
    ci_modules.py FILE...    what a change to these files would run

Prints `modules=[...]` for $GITHUB_OUTPUT: the modules to run and the jobs each one has.

A module here is a folder like providers/flagd. Every Go module in or below it
(providers/flagd/e2e, providers/flagd/tck) belongs to it, and it depends on the
folders whose Go modules one of its go.mod files requires, ignoring versions.

A provider with a tck module also gets a tck job; it blocks with <module>/.tck-blocking.

- A pull request runs the modules it changes and the modules depending on them.
- A change outside the modules (Makefile, workflows, this script, build config) runs all.
- A change to any go.mod or go.sum runs all: all modules resolve in one workspace.
- A change to documentation or release metadata runs nothing.
- Every other event, and an empty diff, runs all.
- If git cannot compare with the base branch, discovery fails, and with it CI Gate.
"""

import json
import os
import re
import subprocess
import sys
from pathlib import Path

PREFIX = "github.com/open-feature/go-sdk-contrib/"

# paths no job builds or tests
IGNORED = re.compile(
    r"(?!.*/testdata/).*\.md"
    r"|LICENSE|CODEOWNERS|\.github/component_owners\.yml"
    r"|renovate\.json|release-please-config\.json|\.release-please-manifest\.json"
)


def read_modules(root):
    """Returns {module folder: folders of the modules it depends on}."""
    folders, paths, texts = {}, {}, {}
    for go_mod in sorted(root.glob("*/**/go.mod")):
        parts = go_mod.parent.relative_to(root).parts
        if any(part.startswith(".") for part in parts):
            continue  # worktrees and the like, not part of the repository
        # the folders end up in shell commands
        if not all(re.fullmatch(r"[\w.-]+", part) for part in parts):
            sys.exit(f"unexpected characters in the module path {'/'.join(parts)!r}")
        folder = "/".join(parts[:2])
        text = go_mod.read_text()
        folders.setdefault(folder, set())
        texts.setdefault(folder, []).append(text)
        declared = re.search(r"^module\s+(\S+)", text, re.MULTILINE)[1]
        # without a major version: flagd's e2e requires tests/flagd, which declares tests/flagd/v2
        paths[re.sub(r"/v\d+$", "", declared)] = folder
    # an empty matrix would skip every job and leave the gate green
    if not folders:
        sys.exit("no Go modules found")

    for folder, go_mods in texts.items():
        for path, other in paths.items():
            # a require line: the path, perhaps a major version, then a version
            required = re.compile(rf"^(?:require)?\s+{re.escape(path)}(?:/v\d+)?\s+v", re.MULTILINE)
            if other != folder and path.startswith(PREFIX) and any(required.search(text) for text in go_mods):
                folders[folder].add(other)
    return folders


def closure(start, edges):
    """Returns the nodes in start and everything reachable from them."""
    seen, todo = set(), list(start)
    while todo:
        node = todo.pop()
        if node not in seen:
            seen.add(node)
            todo.extend(edges[node])
    return seen


def changed_files(root, event, base):
    """Returns the files a pull request changes, or None for any other event."""
    if event != "pull_request":
        return None
    # three dots: compare with the merge base, so only the pull request's own changes count
    command = ["git", "-C", str(root), "diff", "--name-only", "--no-renames", "-z", f"origin/{base}...HEAD"]
    output = subprocess.run(command, check=True, stdout=subprocess.PIPE, text=True).stdout
    return [path for path in output.split("\0") if path]


def plan(root, changed):
    """Returns the modules to run for the changed files; None or an empty list runs all."""
    modules = read_modules(root)

    run_all = not changed
    touched = set()
    for path in changed or []:
        if IGNORED.fullmatch(path):
            continue
        module = next((m for m in modules if path == m or path.startswith(m + "/")), None)
        # one workspace resolves all modules, so a bump in one changes what the others build with
        if module is None or path.rsplit("/", 1)[-1] in ("go.mod", "go.sum"):
            run_all = True
        else:
            touched.add(module)

    dependents = {m: {other for other in modules if m in modules[other]} for m in modules}
    affected = set(modules) if run_all else closure(touched, dependents)

    def has_tck(module):
        return module.startswith("providers/") and (root / module / "tck/go.mod").is_file()

    def blocks(module):
        return (root / module / ".tck-blocking").exists()

    # a marker that gates nothing, e.g. because the suite moved, must not pass silently
    for marker in root.glob("*/*/.tck-blocking"):
        folder = marker.parent.relative_to(root).as_posix()
        if folder not in modules or not has_tck(folder):
            sys.exit(f"{folder} has .tck-blocking but no tck module")

    def name(module):
        # tests/flagd and providers/flagd: the provider keeps the short name
        kind, short = module.split("/", 1) if "/" in module else ("", module)
        taken = kind != "providers" and any(other != module and other.endswith("/" + short) for other in modules)
        return module if taken else short

    def jobs(module):
        return {"name": name(module), "dir": module, "tck": has_tck(module), "tck-blocking": blocks(module)}

    return [jobs(m) for m in sorted(affected)]


def main(arguments):
    root = Path(__file__).resolve().parents[2]
    changed = arguments or changed_files(root, os.environ.get("GITHUB_EVENT_NAME"), os.environ.get("GITHUB_BASE_REF"))
    # repr, because a file name with a new line could start a workflow command
    names = "not a pull request" if changed is None else " ".join(map(repr, changed))
    print("changed files:", names, file=sys.stderr)
    print("modules=" + json.dumps(plan(root, changed), separators=(",", ":")))


if __name__ == "__main__":
    main(sys.argv[1:])
