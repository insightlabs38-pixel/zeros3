"""Exact actual PNG producer zlib stream reconstruction including window header."""
import pathlib,sys,json,hashlib,struct,zlib,collections
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest();s=pathlib.Path('studies/4418/reference.py').read_text();exec(s[s.index('def chunks('):s.index('def unpack_png(')].replace('def makechunk','def makechunk'))
def u(b):return int.from_bytes(b,'big')
rows=[]
for q in json.load(open('studies/4418/out/result.json'))['rows']:
 b=(root/q['file']).read_bytes();z=b[q['wireOffset']:q['wireOffset']+q['wireBytes']];assert sha(z)==q['wireSHA'];c=chunks(z);idat=b''.join(a for k,a,off in c if k==b'IDAT');raw=zlib.decompress(idat);assert sha(raw)==q['filteredSHA'];matches=[];payloadMatches=[]
 for wb in range(9,16):
  for level in range(1,10):
   for strategy in (zlib.Z_DEFAULT_STRATEGY,zlib.Z_FILTERED,zlib.Z_HUFFMAN_ONLY,zlib.Z_RLE,zlib.Z_FIXED):
    for mem in (8,9):
     obj=zlib.compressobj(level,zlib.DEFLATED,wb,mem,strategy);new=obj.compress(raw)+obj.flush()
     if new==idat:matches.append([wb,level,strategy,mem])
     elif new[2:]==idat[2:]:payloadMatches.append([wb,level,strategy,mem])
 # First try canonical zlib match; second exact original two-byte header plus
 # identical actual deflate+Adler (libpng can lower advertised window).
 choices=matches or payloadMatches
 assert choices
 wb,level,strategy,mem=choices[0];obj=zlib.compressobj(level,zlib.DEFLATED,wb,mem,strategy);new=obj.compress(raw)+obj.flush()
 if not matches:new=idat[:2]+new[2:]
 assert new==idat
 k=0;out=bytearray(z[:8])
 for kind,data,off in c:
  if kind==b'IDAT':n=len(data);data=new[k:k+n];k+=n
  out+=makechunk(kind,data)
 assert k==len(idat) and bytes(out)==z
 rows.append(dict(file=q['file'],wireSHA=q['wireSHA'],wireBytes=len(z),header=idat[:2].hex(),matches=matches,payloadMatches=payloadMatches,chosen=choices[0],headerOverride=not bool(matches)));print(q['file'],matches[:3],payloadMatches[:3],file=sys.stderr,flush=True)
print(json.dumps({'rows':rows,'wireBytes':sum(q['wireBytes'] for q in rows)},separators=(',',':')))
