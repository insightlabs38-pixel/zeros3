from pathlib import Path
import hashlib,json,sys
path=Path(sys.argv[1]);ex=int(Path(sys.argv[2]).read_text())
raw=path.read_bytes()
d=json.loads(raw)
exclude={"process","output","run","identity","skip_reason"}
one=[{k:v for k,v in r.items() if k not in exclude}for r in d["results"] if r.get("test")=="TestDF92LooseInventoryConcurrentPublish"]
meta={k:d.get(k) for k in ("schema","mode","selection_scope","go_version","jobs","inventory","inventory_digest","selection_digest","selected","fresh","reused","passed","statuses","failed","unexpected_skips","not_run","costs_unknown","fast_excluded","build_seconds","wall_seconds","test_cpu_seconds","peak_scratch_mib","exit","finished")}
meta.update({"official_inventory_test":one,"raw_evidence_sha256":hashlib.sha256(raw).hexdigest(),
    "runner_exit":ex,"completed":bool(d.get("finished")) and not d.get("interrupted",False) and ex in (0,1) and ex==d.get("exit")})
print(json.dumps(meta,indent=2,sort_keys=True))
if not meta["completed"]:raise SystemExit(2)
