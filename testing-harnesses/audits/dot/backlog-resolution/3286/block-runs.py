import pathlib,json,sys
base=pathlib.Path(sys.argv[1]);a=json.load(open('studies/3251/out/result.json'))+json.load(open(base/'zs-pq-bloom3254'/'queries.json'))
rows=[]
for mode in ['two','full']:
 old=new=wire=0;files={}
 for x in a:
  qs=x['queries'][:2]if mode=='two'else x['queries'];blocks=sorted({q['block']for q in qs});runs=sum(i==0 or b!=blocks[i-1]+1 for i,b in enumerate(blocks));key=x['file'];f=files.setdefault(key,dict(filters=0,unique_blocks=0,adjacent_runs=0,wire_bytes=0));f['filters']+=1;f['unique_blocks']+=len(blocks);f['adjacent_runs']+=runs;f['wire_bytes']+=32*len(blocks);old+=len(blocks);new+=runs;wire+=32*len(blocks)
 rows.append(dict(mode=mode,filters=len(a),block_reads_before=old,adjacent_reads_after=new,bitset_wire_bytes_unchanged=wire,files=files))
print(json.dumps(rows,indent=2))
