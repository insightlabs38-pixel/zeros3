"""External HDF5 metadata and explicit complete raw source proof; no path discovery."""
import pathlib,sys,json,hashlib,struct,math,itertools
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest()
s=pathlib.Path('studies/4518/reference.py').read_text();exec(s[s.index('s=pathlib.Path'):s.index('rows=[]\nfor study')])
rows=[]
for q in json.load(open('studies/4525/out/result.json'))['rows']:
 folder=root/q['folder'];b=(folder/'source.h5').read_bytes();assert sha(b)==q['fileSHA'];ds,m=modern(b,'weather') if q['modern'] else parse_legacy(b,'weather');ef=m[7][0];assert ef[0]==1 and ef[1:4]==b'\0'*3;alloc,used=struct.unpack_from('<HH',ef,4);heap=int.from_bytes(ef[8:16],'little');assert alloc==used==len(q['segments']) and len(ef)==16+24*used and b[heap:heap+8]==b'HEAP\0\0\0\0'
 heapBytes,free,heapOffset=struct.unpack_from('<QQQ',b,heap+8);names=b[heapOffset:heapOffset+heapBytes];assert len(names)==heapBytes
 l=m[8][0];assert l[0] in (3,4) and l[1]==1 and l[2:10]==b'\xff'*8 and int.from_bytes(l[10:18],'little')==q['logicalBytes']
 sources={}
 for x in q['sources']:
  raw=(folder/x['name']).read_bytes();assert len(raw)==x['bytes'] and sha(raw)==x['sha'];sources[x['name']]=raw
 remaining=q['logicalBytes'];logical=b'';parts=[]
 for j in range(used):
  no,off,res=struct.unpack_from('<QQQ',ef,16+24*j);end=names.index(0,no);name=names[no:end].decode();assert dict(name=name,offset=off,reserved=res)==q['segments'][j];n=min(remaining,res);assert n>0;raw=sources[name];content=raw[off:off+n];zero=n-len(content);parts.append(dict(name=name,logicalOffset=len(logical),sourceOffset=off,bytes=n,physicalBytes=len(content),zeroBytes=zero,physicalSHA=sha(content),pages=[sha(content[j:j+1024]) for j in range(0,len(content),1024)]));logical+=content+b'\0'*zero;remaining-=n
 assert remaining==0 and sha(logical)==q['valueSHA'];rows.append(dict(folder=q['folder'],fileSHA=q['fileSHA'],parts=parts,logicalBytes=len(logical),valueSHA=sha(logical)))
print(json.dumps(dict(rows=rows,files=len(rows),parts=sum(len(q['parts']) for q in rows),logicalBytes=sum(q['logicalBytes'] for q in rows),zeroBytes=sum(p['zeroBytes'] for q in rows for p in q['parts'])),separators=(',',':')))
