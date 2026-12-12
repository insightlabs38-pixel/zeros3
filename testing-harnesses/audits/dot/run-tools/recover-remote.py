#!/usr/bin/env python3
"""Restore the pinned ZeroS3 test base and exact audit sources, without running tests."""
import argparse
import hashlib
import json
import os
from pathlib import Path, PurePosixPath
import re
import subprocess
import tarfile
import tempfile

REPO = "insightlabs38-pixel/zeros3"
BASE = "0796cc9ed88035b0f0ab2eb330faddd6a65dd936"
ENGINE = "649a7525f33c60466fbab33a24e5dac106814c97"
SHA = re.compile(r"[0-9a-f]{40}")
ROOT = re.compile(r"(go\.mod|zeros3\.go|[^/]+_test\.go)")

def download(url, path=None):
    cmd = ["curl", "-fsSL", "--connect-timeout", "15", "--max-time", "220", "--retry", "2", url]
    if path is not None:
        subprocess.run(cmd + ["-o", str(path)], check=True)
        return
    return subprocess.check_output(cmd)

def blob(data):
    return hashlib.sha1(f"blob {len(data)}\0".encode() + data).hexdigest()

def install(prefix, rel, data, sha):
    p = PurePosixPath(rel)
    if p.is_absolute() or ".." in p.parts or not p.parts or not SHA.fullmatch(sha):
        raise SystemExit(f"unexpected manifest entry: {rel}")
    if blob(data) != sha:
        raise SystemExit(f"Git blob mismatch: {rel}")
    out = prefix.joinpath(*p.parts)
    out.parent.mkdir(parents=True, exist_ok=True)
    if out.exists():
        if out.is_symlink() or not out.is_file() or blob(out.read_bytes()) != sha:
            raise SystemExit(f"will not overwrite a different file: {out}")
        return
    with tempfile.NamedTemporaryFile(dir=out.parent, delete=False) as f:
        tmp = Path(f.name)
        f.write(data)
    try:
        # Link the complete file without replacing an existing destination.
        os.link(tmp, out)
    finally:
        tmp.unlink(missing_ok=True)

def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("destination", type=Path)
    parser.add_argument("manifest", type=Path)
    parser.add_argument("--base-archive", type=Path)
    args = parser.parse_args()
    spec = json.loads(args.manifest.read_text())
    revision = spec["audit_revision"]
    if not SHA.fullmatch(revision):
        raise SystemExit("an immutable audit commit SHA is required")
    dest = args.destination.resolve()
    base = dest / f"recovery-df82-83-{BASE[:7]}"
    api = f"https://api.github.com/repos/{REPO}/git"
    commit = json.loads(download(f"{api}/commits/{BASE}"))
    tree = json.loads(download(f"{api}/trees/{commit['tree']['sha']}"))["tree"]
    expected = {x["path"]: x["sha"] for x in tree if x["type"] == "blob" and ROOT.fullmatch(x["path"])}
    if expected.get("zeros3.go") != ENGINE or len(expected) < 100:
        raise SystemExit("unexpected source identity")
    prefix = f"zeros3-{BASE}/"
    got = set()
    with tempfile.TemporaryDirectory() as temp:
        archive = args.base_archive
        if archive is None:
            archive = Path(temp) / "base.tar.gz"
            download(f"https://codeload.github.com/{REPO}/tar.gz/{BASE}", archive)
        with tarfile.open(archive, "r:gz") as f:
            for m in f:
                p = m.name.removeprefix(prefix)
                if m.isfile() and m.name.startswith(prefix) and p in expected:
                    if p in got:
                        raise SystemExit(f"duplicate source archive member: {p}")
                    install(base, p, f.extractfile(m).read(), expected[p])
                    got.add(p)
    if got != expected.keys():
        raise SystemExit(f"incomplete source archive: {sorted(expected.keys()-got)}")
    raw = f"https://raw.githubusercontent.com/{REPO}/{revision}/testing-harnesses/audits/dot"
    for item in spec["scripts"]:
        p, sha = item["path"], item["git_blob"]
        if not re.fullmatch(r"(run-tools|ma\d{4})/[a-zA-Z0-9_.-]+", p):
            raise SystemExit(f"unexpected audit script path: {p}")
        install(dest, p, download(f"{raw}/{p}"), sha)
    print(f"Verified {len(got)} root blobs and {len(spec['scripts'])} audit files. No tests or git writes run.")

if __name__ == "__main__":
    main()
