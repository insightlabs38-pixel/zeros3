import pathlib,json,struct,blosc2
p=pathlib.Path(__file__).parent
rows=json.loads((p/'holdouts.json').read_text())+json.loads((p/'fresh-holdouts.json').read_text())
for r in rows:
 def physical(path):
  b=pathlib.Path(path).read_bytes();h=struct.unpack_from('>I',b,11)[0];n=struct.unpack_from('>Q',b,39)[0];end=h+n;c=struct.unpack_from('<I',b,end+12)[0];raw=blosc2.decompress2(b[end:end+c]);offs=struct.unpack('<'+'Q'*(len(raw)//8),raw);order=[i for i,o in sorted(enumerate(offs),key=lambda x:x[1]) if o<2**63];return order,struct.unpack_from('>I',b,58)[0],n
 a,ch,n=physical(r['old']);b,ch2,n2=physical(r['new']);print(r['name'],'physical',len(a),len(b),'logical changed chunks',r['changed'],'reordered ordinal positions',sum(x!=y for x,y in zip(a,b)),'logical chunk bytes',ch,ch2,'data bytes',n,n2)
