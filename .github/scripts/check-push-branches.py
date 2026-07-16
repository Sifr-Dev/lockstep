#!/usr/bin/env python3
"""Verify the CI push trigger names branches that actually exist.

The push trigger is easy to get wrong: it silently stops running when it names
a branch nobody pushes to. This check compares the declared branches against
the remote's real default branch and against the heads that exist there, so a
wrong name fails a pull request instead of disabling CI unnoticed.
"""

from __future__ import annotations

import re
import subprocess
import sys
import time
from pathlib import Path

WORKFLOW = Path(".github/workflows/ci.yml")
RETRIES = 4


def declared_push_branches(workflow: Path) -> list[str]:
    """Return the branch list under the workflow's on.push trigger."""
    if not workflow.is_file():
        sys.exit(f"{workflow}: not found")

    lines = workflow.read_text().splitlines()
    events = None  # indentation of the `on:` key once seen
    push = None  # indentation of the `push:` key under `on:`
    for index, raw in enumerate(lines):
        if not raw.strip() or raw.lstrip().startswith("#"):
            continue
        indent = len(raw) - len(raw.lstrip())
        stripped = raw.strip()

        if events is None:
            if re.fullmatch(r"on\s*:", stripped):
                events = indent
                # An inline mapping such as `on: push` cannot be parsed here.
                if stripped != "on:":
                    sys.exit(f"{workflow}: unsupported inline on: trigger")
            continue

        if indent <= events and not stripped.startswith("-"):
            break  # left the on: block

        if re.fullmatch(r"push\s*:", stripped):
            push = indent
            continue

        if push is not None and indent <= push:
            break  # left the push: block

        if push is not None and stripped.startswith("branches:"):
            value = stripped[len("branches:") :].strip()
            if value.startswith("[") and value.endswith("]"):
                items = [part.strip() for part in value[1:-1].split(",")]
                return [unquote(item) for item in items if item]
            # Block sequence form:
            #   branches:
            #     - main
            return _block_sequence(lines, index + 1, indent)

    sys.exit(f"{workflow}: no push.branches trigger found")


def _block_sequence(lines: list[str], start: int, parent_indent: int) -> list[str]:
    items: list[str] = []
    for raw in lines[start:]:
        if not raw.strip() or raw.lstrip().startswith("#"):
            continue
        indent = len(raw) - len(raw.lstrip())
        stripped = raw.strip()
        if indent <= parent_indent:
            break
        if not stripped.startswith("-"):
            break
        items.append(unquote(stripped[1:].strip()))
    return items


def unquote(value: str) -> str:
    if len(value) >= 2 and value[0] == value[-1] and value[0] in {'"', "'"}:
        return value[1:-1]
    return value


def _run_git_ls_remote(args: list[str]) -> str:
    """Run `git ls-remote` with retries.

    Remote inspection is the only network call here, and a transient GitHub
    failure must not turn this gate into a false positive or a flaky build.
    """
    last = None
    for attempt in range(1, RETRIES + 1):
        result = subprocess.run(
            ["git", "ls-remote", *args],
            capture_output=True,
            text=True,
        )
        if result.returncode == 0:
            return result.stdout
        last = result.stderr.strip()
        if attempt < RETRIES:
            time.sleep(attempt * 2)
    sys.exit(f"git ls-remote {' '.join(args)} failed after {RETRIES} attempts: {last}")


def remote_default_branch(remote: str) -> str:
    """Ask the remote which branch HEAD points at."""
    stdout = _run_git_ls_remote(["--symref", remote, "HEAD"])
    # Output looks like:
    #   ref: refs/heads/main\tHEAD
    #   <sha>\tHEAD
    for line in stdout.splitlines():
        match = re.match(r"^ref:\s+refs/heads/(\S+)\s+HEAD$", line.strip())
        if match:
            return match.group(1)
    sys.exit(f"{remote}: HEAD is not a symbolic ref; cannot determine the default branch")


def remote_heads(remote: str) -> set[str]:
    stdout = _run_git_ls_remote(["--heads", remote])
    heads = set()
    for line in stdout.splitlines():
        parts = line.split()
        if len(parts) == 2 and parts[1].startswith("refs/heads/"):
            heads.add(parts[1][len("refs/heads/") :])
    return heads


def main(argv: list[str]) -> int:
    remote = argv[1] if len(argv) > 1 else "origin"
    workflow = Path(argv[2]) if len(argv) > 2 else WORKFLOW

    branches = declared_push_branches(workflow)
    if not branches:
        sys.exit(f"{workflow}: push trigger declares no branches")

    default = remote_default_branch(remote)
    heads = remote_heads(remote)

    failures = []
    if default not in branches:
        failures.append(
            f"push trigger {branches} omits the default branch {default!r}; "
            f"pushes to {default} would not run CI"
        )
    for branch in branches:
        if branch not in heads:
            failures.append(
                f"push trigger names {branch!r}, which does not exist on {remote}; "
                "the trigger would never fire"
            )

    if failures:
        for failure in failures:
            print(f"error: {failure}", file=sys.stderr)
        return 1

    print(f"push trigger {branches} covers default branch {default!r}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main(sys.argv))
