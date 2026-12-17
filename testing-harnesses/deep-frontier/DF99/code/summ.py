# summ.py < receipts.jsonl: one line per step.
import json, sys
for l in sys.stdin:
    try: d = json.loads(l)
    except Exception: print(l.rstrip()); continue
    if "label" not in d: print(d); continue
    print(f'{d["label"]:<22} wall={d["wall_s"]:7.2f}s cli_cpu={d["client_cpu_s"]:5.2f} A_cpu={d["srvA_cpu_s"]:5.2f} B_cpu={d["srvB_cpu_s"]:5.2f} reqA={d["pa"]["req"]:5d} reqB={d["pb"]["req"]:5d} B_up={d["pb"]["up_b"]:9d} A_down={d["pa"]["down_b"]:9d} rss={d["client_rss_kb"]} rc={d["rc"]}')
