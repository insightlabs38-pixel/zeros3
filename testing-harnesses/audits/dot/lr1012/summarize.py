from pathlib import Path
import json, sys

def summarize(path):
    rows=[json.loads(l) for l in Path(path).read_text().splitlines()]
    assert len(rows)==36
    for fixture in sorted({r["fixture"] for r in rows}):
        for profile in ("default","prefetch-off","prefetch-on"):
            rr=[r for r in rows if r["profile"]==profile and r["fixture"]==fixture]
            assert len(rr)==6 and len({r["query"] for r in rr})==6
            meta,=[r for r in rr if r["query"]=="metadata"]
            end=max(n+o for o,n in meta["source"])
            foot_start=end-8-meta["parquet_footer"]
            full=sum(o<=foot_start and o+n>=end-8 for o,n in meta["source"])
            offsets=[(o-end,n) for o,n in meta["source"] if o+n>foot_start]
            print(fixture,profile,"count(*)",len(meta["source"]),"foot_calls",len(offsets),"whole_body_calls",full,"near_EOF",offsets)
            for r in rr:
                m=r["layouts"]
                print("  ",r["query"],r["source_bytes"],r["source_calls"],*(f'{m[k]["cold_bytes"]}:{m[k]["cold_frames"]}/{m[k]["union_bytes"]}:{m[k]["union_frames"]}' for k in ("unsplit","body-inline8","end16384","end65536")))
if __name__=="__main__":
    summarize(sys.argv[1])
