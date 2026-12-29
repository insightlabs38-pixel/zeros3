from index import *
manifest=json.loads(pathlib.Path(sys.argv[1]).read_text());docs=manifest['documents'];dsets={}
for d in docs:dsets.setdefault(d['release'],[]).append(d)
assert len(dsets)==16
result=[]
for T in (2,4,8):
 with tempfile.TemporaryDirectory(prefix="puffer-reference-",dir=sys.argv[2])as tmp:
    idx=Index(pathlib.Path(tmp),T);bytag={};kept={};release_rows=[]
    for i,(tag,ds) in enumerate(sorted(dsets.items())):
        inside=internal(ds)
        rejects=idx.screen(inside,tag);assert rejects==oracle_screen(inside,bytag,tag)
        good=[d for d in inside if identity(d) not in rejects]
        bytag[tag]=keys(inside);kept[tag]=keys(good)
        idx.commit(tag,bytag[tag],protected=(i==0));idx.verify(bytag)
        release_rows.append(dict(tag=tag,incoming=len(ds),inside=len(inside),historical_rejected=len(rejects),kept=len(good)))
        # Latest segment deliberately not compacted; exact retry excludes own tag.
        rerun=idx.screen(inside,tag);assert rerun==rejects
        idx.commit(tag,bytag[tag],protected=(i==0));idx.verify(bytag)
    before=idx.storage()
    # Unreferenced staging file is not visible; no simulated process durability claim.
    probes=docs[:128];prior=idx.screen(probes)
    atomic(idx.root/'orphan.bin',struct.pack('<Q',probes[0]['keys'][0]))
    assert idx.screen(probes)==prior;(idx.root/'orphan.bin').unlink()
    # Older mixed segment cannot be retried as if it were unmerged.
    mixed=next(s for s in idx.segments if len(s['tags'])>1)
    victim=mixed['tags'][0]
    try:idx.screen(dsets[victim],victim)
    except ValueError:pass
    else:raise AssertionError("mixed tag retry silently included its own state")
    protected=sorted(dsets)[0]
    withdraw=[]
    for tag in (victim,protected):
        n,bytes_rebuilt=idx.withdraw(tag);del bytag[tag];del kept[tag];idx.verify(bytag)
        actual=idx.screen(docs);assert actual==oracle_screen(docs,bytag)
        accepted_only=oracle_screen(docs,kept)
        assert accepted_only<=actual
        withdraw.append(dict(tag=tag,affected_lineage=n,bytes_rebuilt=bytes_rebuilt,source_history_hits=len(actual),accepted_only_hits=len(accepted_only),history_only=len(actual-accepted_only)))
    result.append(dict(T=T,releases=release_rows,before=before,after=idx.storage(),compaction_bytes=idx.compact_bytes,withdraw_bytes=idx.withdraw_bytes,merges=idx.merges,commits=idx.commits,comparisons=idx.compares,withdraw=withdraw,screen_s=idx.screen_s,write_s=idx.write_s))
print(json.dumps(result,sort_keys=True,indent=2))
