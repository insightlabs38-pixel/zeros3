import pathlib,sys,json,hashlib,random,pyarrow.parquet as pq
pins=json.load(open(sys.argv[1]));out=[]
for x in pins:
    p=pathlib.Path(x['path']);raw=p.read_bytes();assert hashlib.sha256(raw).hexdigest()==x['sha']
    m=pq.ParquetFile(p).metadata;cols=m.num_columns
    ranges={}
    for g in range(m.num_row_groups):
        rg=m.row_group(g)
        for c in range(cols):
            z=rg.column(c);a=min(v for v in(z.dictionary_page_offset,z.data_page_offset)if v is not None and v>=0);b=a+z.total_compressed_size
            assert 4<=a<b<=len(raw)-m.serialized_size-8;ranges[g,c]=(a,b)
    queries=[]
    for g in(0,m.num_row_groups//4,m.num_row_groups//2,3*m.num_row_groups//4,m.num_row_groups-1):
        for cs in (tuple(range(cols)),(0,cols//4,cols//2,cols-1),tuple(sorted(random.Random(g+3794).sample(range(cols),min(8,cols))))):
            q=[]
            for c in cs:
                a,b=ranges[g,c];q.append(dict(offset=a,length=b-a,sha=hashlib.sha256(raw[a:b]).hexdigest()))
            queries.append(dict(group=g,cols=len(cs),ranges=q))
    out.append(dict(name=p.name,path=str(p),sha=x['sha'],size=len(raw),queries=queries))
print(json.dumps(out,sort_keys=True,separators=(',',':')))
