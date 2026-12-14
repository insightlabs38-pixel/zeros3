"""score.py W SET FAMILY...: frozen scoring (FROZEN.md). Prints per family/shape/arm/step
median [min..max] wall, cpu, device writes, remote GET bytes/requests, the correctness gate
(every step rc=0, first-read digest equals the source file, deep verify of the local restore
clean, verify after release), and artifact allocation."""
import json, os, statistics, subprocess, sys
W, SET, fams = sys.argv[1], sys.argv[2], sys.argv[3:]
here = os.path.dirname(os.path.abspath(__file__))
STEPS = "B0 B1 B2 B3 V3 V3P R3R T3R R3L D3L REL COL V3b".split()
def rows(tags):
    out = subprocess.run([sys.executable, "-I", os.path.join(here, "summ.py"), W, *tags], capture_output=True, text=True, check=True).stdout
    return [json.loads(l) for l in out.splitlines() if l.strip()]
def med(v): return f"{statistics.median(v):.2f} [{min(v):.2f}..{max(v):.2f}]"
gate = []
for fam in fams:
    for tier in (1, 0):
        print(f"\n## {fam} TIER={tier}")
        for arm in ("inc", "aa", "new"):
            tags = [f"{SET}-{fam}-t{tier}-{arm}-r{k}" for k in (1, 2, 3)]
            tags = [t for t in tags if os.path.isdir(f"{W}/out/{t}")]
            if not tags: continue
            rs = rows(tags)
            for t in tags:
                o = f"{W}/out/{t}"
                got = open(f"{o}/T3R.out").read().split()[:1] if os.path.exists(f"{o}/T3R.out") else []
                want = open(f"{o}/T3R.want").read().split()[:1] if os.path.exists(f"{o}/T3R.want") else ["?"]
                d3l = json.load(open(f"{o}/D3L.out")) if os.path.exists(f"{o}/D3L.out") else {}
                bad = [d["step"] for d in rs if d["tag"] == t and d["rc"] != 0]
                d3ok = bool(d3l) and d3l.get("journal_ok") and not d3l.get("issues") and d3l.get("missing") == 0 and d3l.get("corrupt") == 0 and d3l.get("invalid") == 0
                ok = not bad and got == want and d3ok and len([d for d in rs if d["tag"] == t]) >= 12
                gate.append((t, ok, bad, got == want))
            art = [int(open(f"{W}/out/{t}/du.art").read().split()[-2]) / 1e6 for t in tags]
            print(f"{arm:4} n={len(tags)} artifacts(MB, links once)={med(art)}")
            for st in STEPS:
                ds = [d for d in rs if d["step"] == st]
                if not ds: continue
                r = lambda d: d.get("remote", {})
                print(f"  {st:4} wall {med([d['wall_s'] for d in ds])}  cpu {med([d['user_s']+d['sys_s'] for d in ds])}"
                      f"  wrMB {med([d['write_bytes']/1e6 for d in ds])}  getMB {med([r(d).get('resp_b',0)/1e6 for d in ds])}"
                      f"  GET {med([r(d).get('GET',0) for d in ds])}  rss {max(d['maxrss_kb'] for d in ds)//1024}M")
print("\n## gate")
for t, ok, bad, dig in gate:
    print(("PASS " if ok else "FAIL ") + t + ("" if ok else f" bad={bad} digest_ok={dig}"))
