#!/usr/bin/env python3
"""F18 root split, part 3 (control only): how much of the whole-file gain does a coder recover that sees only the
previous chunk? Each root file (as linked by run_rootsplit.sh) is cut into fixed 64 KiB blocks; block i is coded by
zstd -19 with block i-1 as its patch reference (prev64), or with the last 32 KiB of block i-1 (prev32, the engine's
dictionary cap); block 0 is coded alone. Rows F18_ROOTPREV appended to raw/rootsplit.jsonl.
usage: python3 -I code/root_prev_ctl.py SCRATCH"""
import glob, json, os, subprocess, sys, tempfile

BS = 65536


def zsize(data, ref=None, tmp=None):
    cmd = ["zstd", "-q", "-19", "-c"]
    if ref is not None:  # --patch-from needs the target as a file, not stdin
        p, t = os.path.join(tmp, "ref"), os.path.join(tmp, "tgt")
        with open(p, "wb") as f:
            f.write(ref)
        with open(t, "wb") as f:
            f.write(data)
        return len(subprocess.run(cmd + ["--patch-from=" + p, t], capture_output=True, check=True).stdout)
    return len(subprocess.run(cmd, input=data, capture_output=True, check=True).stdout)


def main():
    root = os.path.join(sys.argv[1], "rootc", "root")
    with tempfile.TemporaryDirectory(dir=sys.argv[1]) as tmp, open("raw/rootsplit.jsonl", "a") as out:
        for d in sorted(glob.glob(root + "/*/")):
            fam = os.path.basename(d.rstrip("/"))
            if fam == "tiny":
                continue
            data = open(glob.glob(d + "*")[0], "rb").read()
            blocks = [data[i:i + BS] for i in range(0, len(data), BS)]
            p64 = p32 = zsize(blocks[0])
            for i in range(1, len(blocks)):
                p64 += zsize(blocks[i], blocks[i - 1], tmp)
                p32 += zsize(blocks[i], blocks[i - 1][-32768:], tmp)
            out.write(json.dumps({"kind": "F18_ROOTPREV", "family": fam, "logical": len(data), "blocks": len(blocks),
                                  "zstd19_prev64": p64, "zstd19_prev32": p32}) + "\n")
            out.flush()
    print("ROOTPREV-DONE")


main()
