"""tab.py W TAG...: one table row per step (from summ.py's JSON lines)."""
import json, subprocess, sys, os
w, tags = sys.argv[1], sys.argv[2:]
here = os.path.dirname(os.path.abspath(__file__))
out = subprocess.run([sys.executable, "-I", os.path.join(here, "summ.py"), w, *tags], capture_output=True, text=True, check=True).stdout
order = "B0 B1 B2 B3 V3 V3P R3R T3R R3L D3L R3B D3B REL COL V3b".split()
rows = [json.loads(l) for l in out.splitlines() if l.strip()]
rows.sort(key=lambda d: (tags.index(d["tag"]), order.index(d["step"]) if d["step"] in order else 99))
print(f"{'tag':10} {'step':4} rc {'wall':>6} {'cpu':>5} {'rssM':>5} {'wrMB':>7} {'GET':>4} {'getMB':>6} {'PUT':>3}")
for d in rows:
    r = d.get("remote", {})
    print(f"{d['tag']:10} {d['step']:4} {d['rc']:2} {d['wall_s']:6.2f} {d['user_s']+d['sys_s']:5.2f} {d['maxrss_kb']//1024:5} {d['write_bytes']/1e6:7.2f} {r.get('GET',0):4} {r.get('resp_b',0)/1e6:6.2f} {r.get('PUT',0):3}")
