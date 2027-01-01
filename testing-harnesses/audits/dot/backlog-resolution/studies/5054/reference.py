import pathlib,json,hashlib,pyarrow.parquet as pq,sys,collections
r=pathlib.Path(__file__).resolve().parents[2];root=pathlib.Path(sys.argv[1])
a=[json.loads(l) for l in (r/'studies/5040/out/external.jsonl').read_text().splitlines()]
assert len(a)==96
by=collections.defaultdict(dict)
for x in a:
 p=root/x['file'];assert hashlib.sha256(p.read_bytes()).hexdigest()==x['wire_sha']
 stem=x['file'][:-len('.parquet')];source,mode,codec=stem.rsplit('-',2)
 by[(source,mode)][codec]=(x,p)
for (source,mode),arms in sorted(by.items()):
 assert len(arms)==4
 refs={}
 for codec,(x,p) in arms.items():
  q=pq.ParquetFile(p);md=q.metadata;refs[codec]=[ (g,c,md.row_group(g).column(c).path_in_schema,md.row_group(g).column(c).num_values,md.row_group(g).column(c).total_compressed_size) for g in range(md.num_row_groups) for c in range(md.num_columns) ]
 old=refs['none']
 for v in refs.values():assert len(v)==len(old) and all(x[:4]==y[:4] for x,y in zip(old,v))
 base=sum(x[4] for x in old);snp=refs['snappy'];snpbytes=sum(x[4] for x in snp)
 for cutoff in [0,256,1024,4096,16384,65536,262144]:
  sel=[x[4]>=cutoff for x in old];chosen=sum((y[4] if yes else x[4]) for x,y,yes in zip(old,snp,sel))
  print(json.dumps(dict(source=source,mode=mode,cutoff=cutoff,chunks=len(old),selected=sum(sel),stock_bytes=base,all_snappy_bytes=snpbytes,threshold_bytes=chosen,exact_oracle_bytes=sum(min(x[4],y[4]) for x,y in zip(old,snp)),expanded_chunks=sum(yes and y[4]>x[4] for x,y,yes in zip(old,snp,sel)),expanded_bytes=sum(max(0,y[4]-x[4]) for x,y,yes in zip(old,snp,sel) if yes),max_expansion=max([0]+[y[4]-x[4] for x,y,yes in zip(old,snp,sel) if yes]),footer_and_offsets_not_charged=True),sort_keys=True))
