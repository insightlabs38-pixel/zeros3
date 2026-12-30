"""Independent exact HDF5 integer scale-offset edge grammar and canonical original stage."""
import pathlib,sys,json,hashlib,struct
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest()
rows=[]
for q in json.load(open('studies/4505/out/result.json'))['rows']:
 b=(root/q['file']).read_bytes();assert sha(b)==q['fileSHA'];p=q['params'];dtype=p[4];bits=dtype*8;signed=bool(p[5]);endian='little' if p[6]==0 else 'big';count=p[2];filavail=bool(p[7]);fillbits=(p[8] | p[9]<<32)&((1<<bits)-1);fill=fillbits-(1<<bits) if signed and fillbits&(1<<(bits-1)) else fillbits
 assert p[0]==2 and 0<p[1]<bits and p[3]==0 and filavail==(q['fill'] is not None) and (not filavail or fill==q['fill'])
 chunks=[]
 for c in q['chunks']:
  z=b[c['offset']:c['offset']+c['wireBytes']];assert sha(z)==c['wireSHA'];assert c['mask']==0;nb=int.from_bytes(z[:4],'little');baseSize=z[4];assert baseSize==8 and not any(z[13:21]);base=int.from_bytes(z[5:13],'little',signed=signed);assert 0<=nb<=bits
  if nb==bits:
   assert base==0 and len(z)==21+count*dtype
   v=[int.from_bytes(z[i:i+dtype],'little',signed=signed) for i in range(21,len(z),dtype)]
  else:
   assert len(z)==21+(count*nb)//8+1
   stream=int.from_bytes(z[21:],'big');shift=len(z[21:])*8;mask=(1<<nb)-1;v=[]
   for _ in range(count):shift-=nb;code=(stream>>shift)&mask;v.append(fill if filavail and code==mask else base+code)
   assert stream&((1<<shift)-1)==0
  raw=b''.join(x.to_bytes(dtype,endian,signed=signed) for x in v);assert sha(raw)==c['rawSHA'] and raw.hex()==c['rawHex'],(q['file'],c['coordinates'],nb,base)
  nonfill=[x for x in v if not filavail or x!=fill];refbase=min(nonfill) if nonfill else 0;diff=max(nonfill)-refbase if nonfill else 0;nwidth=p[1];assert nwidth==nb,(q['file'],c['coordinates'],nwidth,nb)
  if nb==bits:again=struct.pack('<IB',nb,8)+b'\0'*16+b''.join(x.to_bytes(dtype,'little',signed=signed) for x in v)
  else:
   assert refbase==base;stream=0
   for x in v:stream=(stream<<nb)|(mask if filavail and x==fill else x-base)
   again=struct.pack('<IB',nb,8)+base.to_bytes(8,'little',signed=signed)+b'\0'*8+(stream<<shift).to_bytes(len(z)-21,'big')
  assert again==z
  chunks.append(dict(coordinates=c['coordinates'],bits=nb,base=base,rawSHA=sha(raw),wireSHA=sha(z),wireBytes=len(z),fullwidth=nb==bits,externalLogicalExact=q['logicalExact']))
 rows.append(dict(file=q['file'],externalLogicalExact=q['logicalExact'],inputEquivalent=q['inputEquivalent'],chunks=chunks));print(q['file'],len(chunks),q['logicalExact'],file=sys.stderr,flush=True)
allc=[c for r in rows for c in r['chunks']]
print(json.dumps(dict(rows=rows,files=len(rows),chunks=len(allc),wireBytes=sum(c['wireBytes'] for c in allc),zeroBits=sum(c['bits']==0 for c in allc),fullwidth=sum(c['fullwidth'] for c in allc),externalHeld=sum(not c['externalLogicalExact'] for c in allc)),separators=(',',':')))
