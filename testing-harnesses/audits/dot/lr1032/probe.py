#!/usr/bin/env python3
"""Independently verify reachable footer geometry in the Parquet compatibility corpus."""
from hashlib import sha1,sha256
import json,re,struct,subprocess
from pathlib import Path

here=Path(__file__).resolve().parent
spec=json.loads((here/"corpus.json").read_text())
assert re.fullmatch("[0-9a-f]{40}",spec["commit"]) and spec["repository"]=="apache/parquet-testing"
entries=spec["entries"]
assert len({e["path"] for e in entries})==len(entries)
large=sorted((r for r in entries if r["size"]>65536),key=lambda e:e["path"])
print("candidate_files",len(entries),"eligible_file_lengths",len(large),"bytes_checked",sum(e["size"] for e in large))
print("path whole_bytes footer_bytes body_prefix_remainder thin_frames joint_frames eligible")
for e in large:
    path,n=e["path"],e["size"]
    assert re.fullmatch(r"data/[A-Za-z0-9_./-]+\.parquet",path) and ".." not in path.split("/")
    assert n<5<<20
    url=f'https://raw.githubusercontent.com/apache/parquet-testing/{spec["commit"]}/{path}'
    raw=subprocess.check_output(["curl","-fsSL","--max-time","20","--max-filesize",str(n),url])
    assert len(raw)==n and sha1(f"blob {n}\0".encode()+raw).hexdigest()==e["sha"]
    if raw[:4]!=b"PAR1" or raw[-4:]!=b"PAR1":
        print(path,n,"unscored_non_PAR1")
        continue
    length=struct.unpack("<I",raw[-8:-4])[0]
    assert 0<length<=n-12
    if length+8<=65536:
        print(path,n,length+8,"- - - false")
        continue
    x=length-(65536-8)
    wide=(x+65535)//65536+2
    narrow=(length-(16384-8)+65535)//65536+1
    assert (wide==narrow)==(x%65536==0 or x%65536>16384)
    print(path,n,length+8,x%65536,narrow,wide,wide==narrow,sha256(raw[-8:]).hexdigest())
