#!/usr/bin/env bash
# Check the links between the repo's Markdown files: each relative link points at a file that exists,
# and each #anchor at a heading in it (GitHub's anchor rules: lower case, spaces to dashes, punctuation
# dropped). Links to other sites aren't fetched.
set -euo pipefail

REPO="$(cd -- "$(dirname "${0}")/../.." >/dev/null 2>&1 ; pwd -P)"
cd "${REPO}"
git ls-files -z '*.md' | python3 -I -c '
import os, re, sys

def anchors(path):
    out = set()
    for line in open(path, encoding="utf-8"):
        m = re.match(r"^#+\s+(.*)", line)
        if m:
            out.add(re.sub(r"[^\w\- ]", "", m.group(1).strip().lower()).replace(" ", "-"))
    return out

bad = []
for f in sys.stdin.read().split("\0"):
    if not f:
        continue
    for m in re.finditer(r"\]\((\.{0,2}/?[^)#\s:]*)?(#[^)\s]+)?\)", open(f, encoding="utf-8").read()):
        target, anchor = m.groups()
        if not target and not anchor:
            continue
        path = os.path.normpath(os.path.join(os.path.dirname(f), target)) if target else f
        if not os.path.exists(path):
            bad.append(f"{f}: {m.group(0)}: no such file")
        elif anchor and path.endswith(".md") and anchor[1:] not in anchors(path):
            bad.append(f"{f}: {m.group(0)}: no such heading")
for b in bad:
    print("FAIL", b)
print("links:", "ok" if not bad else f"{len(bad)} broken")
sys.exit(1 if bad else 0)
'
