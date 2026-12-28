import json,pathlib,sys,tiledb
root=pathlib.Path(sys.argv[1]);ctx=tiledb.Ctx(tiledb.Config({'sm.compute_concurrency_level':2,'sm.io_concurrency_level':2}))
rows=[]
for p in sorted(root.iterdir()):
 if not p.is_dir():continue
 f=tiledb.array_fragments(str(p),ctx=ctx)
 rows.append(dict(array=p.name,uris=[pathlib.Path(x).name for x in f.uri],timestamps=[list(x) for x in f.timestamp_range],to_vacuum=[pathlib.Path(x).name for x in f.to_vacuum],markers={x.name:x.read_text().splitlines() for x in sorted((p/'__commits').iterdir()) if x.suffix in ('.con','.ign','.vac')},physical=sorted(x.name for x in (p/'__fragments').iterdir())))
print(json.dumps(rows,indent=2))
