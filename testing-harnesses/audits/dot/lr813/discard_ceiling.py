#!/usr/bin/env python3
"""Read immutable native fixtures, create byte projection in disposable files."""
import argparse
import hashlib
import importlib.util
import json
import os
import pathlib
import random
import struct
import tempfile

spec = importlib.util.spec_from_file_location(
    "seal_view", pathlib.Path(__file__).resolve().parents[1]/"lr812"/"measure_seals.py")
m = importlib.util.module_from_spec(spec)
spec.loader.exec_module(m)


def group(path):
    raw = path.read_bytes()
    assert raw[:4] == b"ZRG1"
    sealed = raw[-4:] == b"ZRGE"
    end = struct.unpack_from("<Q",raw,len(raw)-m.TR)[0] if sealed else len(raw)
    offset = m.HDR
    rows = []
    while offset < end:
        kind, p, n = m.frame(raw,offset)
        assert kind in (1,2)
        digest = p[7:39] if kind==1 else p[:32]
        rows.append((kind,digest,offset,n))
        offset += n
    assert offset == end
    if sealed:
        kind, p, _ = m.frame(raw,end)
        assert kind==3 and rows==m.records(p)
    return raw, sealed, end, rows


def extents(pages):
    result = []
    for p in pages:
        if result and result[-1][1] == p:
            result[-1][1] += 1
        else:
            result.append([p,p+1])
    return result


def skipped(selection, rows):
    if selection=="stripe20":
        return {j for j in range(len(rows)) if j%5==4}
    if selection=="cluster20":
        return set(range(len(rows)//5))
    if selection=="stripe":
        # Four out of five retired, no run above four frames.
        return {j for j in range(len(rows)) if j%5!=4}
    if selection=="cluster":
        return set(range(len(rows)*4//5))
    if selection=="half-random":
        return set(random.Random(813).sample(range(len(rows)),len(rows)//2))
    raise ValueError(selection)


def run_seed(folder, scratch):
    paths = sorted(folder.glob("*.zrg"))
    assert paths
    files = [group(p) for p in paths]
    winners = {}
    for i, (_,_,_,rows) in enumerate(files):
        for j, (_,digest,_,_) in enumerate(rows):
            winners[digest] = (i,j)
    report = []
    for mode in ("native","stripe20","cluster20","stripe","cluster","half-random"):
        for i, (d,sealed,end,rows) in enumerate(files):
            # Only sealed files get charged a hypothetical discard. Preserve all
            # tombs conservatively; recovery is not part of this model.
            stale = (set() if not sealed else {
                j for j,(kind,digest,_,_) in enumerate(rows)
                if kind==1 and winners[digest]!=(i,j)}
                if mode=="native" else
                {j for j in skipped(mode,rows) if rows[j][0]==1})
            stale_bytes = sum(rows[j][3] for j in stale)
            essential = [(0,m.HDR),(end,len(d))] + [
                (off,off+n) for j,(_,_,off,n) in enumerate(rows) if j not in stale]
            for page in (4096,16384,65536):
                total = len(d)//page
                occupied = {k for a,b in essential if a<b
                            for k in range(a//page,(b-1)//page+1)}
                candidate = sorted(set(range(total))-occupied)
                xs = extents(candidate)
                # Independent interval proof; only aligned pages wholly within
                # a contiguous run of dead records may be omitted.
                da = sorted((rows[j][2], rows[j][2]+rows[j][3]) for j in stale)
                merged=[]
                for a,b in da:
                    if merged and merged[-1][1] == a:
                        merged[-1][1] = b
                    else:
                        merged.append([a,b])
                exact = [p for a,b in merged for p in range((a+page-1)//page,b//page)]
                assert exact == candidate
                row = dict(group=paths[i].name, file_bytes=len(d), mode=mode, page=page,
                           source_sha256=hashlib.sha256(d).hexdigest(), aligned_bytes=len(candidate)*page,
                           logically_stale_bytes=stale_bytes, candidate_extents=len(xs),
                           estimated_rewrite_live_frame_bytes=sum(rows[j][3] for j in range(len(rows)) if j not in stale))
                if page==4096:
                    a=scratch/"dense"
                    b=scratch/"shadow"
                    with a.open("wb") as f:
                        f.write(d); f.flush(); os.fsync(f.fileno())
                    with b.open("w+b") as f:
                        f.truncate(len(d))
                        for at in range(0,len(d),page):
                            if at//page not in candidate:
                                f.seek(at)
                                f.write(d[at:at+page])
                        f.flush(); os.fsync(f.fileno())
                        for p,q in essential:
                            if q<=p:
                                continue
                            f.seek(p)
                            assert f.read(q-p)==d[p:q]
                    row["scratch_physical_saved"]=512*(a.stat().st_blocks-b.stat().st_blocks)
                    a.unlink()
                    b.unlink()
                report.append(row)
    out = {}
    for mode in ("native","stripe20","cluster20","stripe","cluster","half-random"):
        out[mode] = {}
        for page in (4096,16384,65536):
            rr=[r for r in report if r["mode"]==mode and r["page"]==page]
            fields=("file_bytes","aligned_bytes","logically_stale_bytes","candidate_extents",
                    "estimated_rewrite_live_frame_bytes")
            if page==4096:
                fields+=("scratch_physical_saved",)
            aggregate={k:sum(r[k] for r in rr) for k in fields}
            out[mode][page]=aggregate
    return dict(totals=out, individual=report)


if __name__=="__main__":
    ap=argparse.ArgumentParser()
    ap.add_argument("src",nargs="+",metavar="LABEL=DIR")
    args=ap.parse_args()
    report={}
    with tempfile.TemporaryDirectory(prefix="lr813-") as d:
        for src in args.src:
            k,v=src.split("=",1)
            report[k]=run_seed(pathlib.Path(v),pathlib.Path(d))
    print(json.dumps(report,sort_keys=True,indent=2))
