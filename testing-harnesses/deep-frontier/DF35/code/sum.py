import json,sys
for line in open(sys.argv[1]):
    r=json.loads(line); n=r["objects"]
    for st in ("after_put","after_maint"):
        if st not in r: continue
        c=r[st]["classes"]; rc=r[st]["records"]
        tot=sum(v["alloc"] for v in c.values()); app=sum(v["apparent"] for v in c.values())
        parts=" ".join(f'{k}={v["alloc"]/n:.0f}' for k,v in sorted(c.items(),key=lambda kv:-kv[1]["alloc"]) if v["alloc"]/n>=1)
        print(f'{r["family"][:12]:12} {r["lane"]:3} {st:11} n={n} logical={r["logical"]} alloc={tot} app={app} per_obj_alloc={tot/n:.0f} chunkStored={rc["ChunkStored"]} manStored/obj={rc["ManifestStored"]/n:.0f} manLog/obj={rc["ManifestLogical"]/n:.0f} recHdr/obj={rc["RecordHeaders"]/n:.0f} idx/obj={rc["IndexBytes"]/n:.0f} | {parts}')
    for st in ("read_after_put","read_after_maint"):
        if st in r: m=r[st]; print(f'   {st}: open={m["open_s"]*1e3:.1f}ms heapΔ={m["open_heap_delta"]} head50={m["head_p50_us"]:.1f} get50={m["get_p50_us"]:.1f} list={m["list_s"]*1e3:.1f}ms')
    print(f'   put wall={r["put_wall_s"]:.1f}s writes={r["put_write_bytes"]/n:.0f}B/obj maint={r.get("maint_wall_s",0):.1f}s')
