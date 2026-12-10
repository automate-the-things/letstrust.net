#!/usr/bin/env python3
# Vendored from the handbook, software/scripts/check-doc-links.py at f09684f.
# This repository's CI token cannot read the handbook, so CI runs this copy.
# Keep it in step with the handbook's copy; change it there first.
"""Report markdown links that do not resolve to a file on disk.

Usage: check-doc-links.py [path ...]      (default: repo root)

Skips URLs, mailto:, and bare anchors. Placeholder targets containing <angle>
segments are template variables, not links, and are ignored. A fenced code
block (``` or ~~~) is an example written for another document, not a link
here, so its lines are not checked.

Exit status 1 if any broken link is found, so it can gate a commit.
"""
import os
import pathlib
import re
import sys

LINK = re.compile(r'\[[^\]]*\]\(([^)\s]+)(?:\s+"[^"]*")?\)')
SKIP_SCHEME = ("http://", "https://", "mailto:", "#")
PLACEHOLDER = re.compile(r"<[^>]+>")
FENCE = re.compile(r"^\s{0,3}(`{3,}|~{3,})")


def check(root):
    bad = []
    for dirpath, dirnames, filenames in os.walk(root):
        dirnames[:] = [d for d in dirnames if d != ".git"]
        # A file under `templates/` is COPIED INTO another repository, so its
        # relative links are written for the destination (`../handbook/...`
        # from a project root) and cannot resolve here. A README beside them
        # is read where it sits, so it is checked like any other document.
        in_templates = "templates" in pathlib.PurePath(
            os.path.relpath(dirpath, root)).parts
        for fn in filenames:
            if not fn.endswith(".md"):
                continue
            if in_templates and fn != "README.md":
                continue
            path = os.path.join(dirpath, fn)
            with open(path, encoding="utf-8", errors="replace") as fh:
                fence = None
                for lineno, line in enumerate(fh, 1):
                    m = FENCE.match(line)
                    if m:
                        mark = m.group(1)
                        if fence is None:
                            fence = mark
                        elif mark[0] == fence[0] and len(mark) >= len(fence):
                            fence = None
                        continue
                    if fence is not None:
                        continue
                    for target in LINK.findall(line):
                        if target.startswith(SKIP_SCHEME) or PLACEHOLDER.search(target):
                            continue
                        rel = target.split("#")[0]
                        if not rel:
                            continue
                        resolved = (rel if rel.startswith("/")
                                    else os.path.normpath(os.path.join(dirpath, rel)))
                        if not os.path.exists(resolved):
                            bad.append((path, lineno, target))
    return bad


def main():
    roots = sys.argv[1:] or ["."]
    bad = []
    for root in roots:
        bad.extend(check(root))
    for path, lineno, target in bad:
        print(f"{path}:{lineno}: broken link -> {target}")
    if bad:
        print(f"\n{len(bad)} broken link(s).", file=sys.stderr)
        print("handbook/software/conventions/documentation.md L113: "
              "'Every cross-document link resolves.'", file=sys.stderr)
        print("Usual cause: a pointer into the handbook whose ../ count does not "
              "match the file's depth. The handbook is a SIBLING of this repo "
              "(../handbook/ from the root, ../../handbook/ one level down, and so "
              "on), so run this with the handbook checked out beside the repo. A "
              "link into any other repo is named as `<repo>/path/to/doc.md` in "
              "backticks, not linked.",
              file=sys.stderr)
        return 1
    print("All markdown links resolve.")
    return 0


if __name__ == "__main__":
    sys.exit(main())
