#!/usr/bin/env python3
"""tab.py FILE...: the JSON lines of life.py as text."""
import json, sys
for f in sys.argv[1:]:
    for l in open(f):
        r = json.loads(l)
        if r["what"] == "push":
            print(f"{r['set']:9} push {r['arm']:5} {r['tag'][:22]:22} image {r['image_mb']:6} MB  push {r['push_s']:5} s  after {r['after_s']:5} s  cpu {r['cpu_s']:6} s  store {r['store_mb']:6} MB")
        else:
            print(f"{r['set']:9} pull {r['arm']:5} {r['tag'][:22]:22} {r['link']:7} {'next' if r['held'] else 'cold'}  {r['wall_s']:6} s  link {r['link_mb']:6} MB  host cpu {r['host_cpu_s']:5} s  image {r['image_id']}")
