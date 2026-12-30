import hashlib,io,json,pathlib,struct,sys
import laspy,lazrs
roots=list(map(pathlib.Path,sys.argv[1:3]));out=pathlib.Path(sys.argv[3]);out.mkdir(exist_ok=True)
def sha(b):return hashlib.sha256(b).hexdigest()
fs=json.loads(pathlib.Path('studies/4235/out/result.json').read_text());chosen=['laspy/autzen_trim.laz','laspy/simple.laz','laspy/append-bug.laz','laspy/1_4_w_evlr.laz','laspy/simple_with_page.copc.laz','04-1.5-f7.laz'];rows=[]
for idx,n in enumerate(chosen):
 f=next(x for x in fs if x['source']==n);p=roots[f['root']]/n;b=p.read_bytes();assert sha(b)==f['sourceSHA'];off=int.from_bytes(b[96:100],'little');table=struct.unpack_from('<q',b,off)[0];assert table==f['tableOffset'] and table>off
 x=bytearray(b);struct.pack_into('<q',x,off,-1);x+=struct.pack('<q',table);dest=out/f'eof-{idx}.laz';dest.write_bytes(x)
 # External reference decodes full original and the controlled valid
 # alternate pointer representation. No compressed payload edits.
 try:
  a=laspy.read(p,laz_backend=laspy.LazBackend.Lazrs);q=laspy.read(dest,laz_backend=laspy.LazBackend.Lazrs)
  assert a.points.array.tobytes()==q.points.array.tobytes(),"full decoded mismatch"
  with laspy.open(p) as src:
   v=next(y for y in src.header.vlrs if y.user_id=='laszip encoded');v=lazrs.LazVlr(v.record_data_bytes())
  r=io.BytesIO(b);r.seek(off);orig=lazrs.read_chunk_table(r,v)
  r=io.BytesIO(x);r.seek(off);new=lazrs.read_chunk_table(r,v);assert new==orig,("table mismatch",orig[:2],new[:2]);cursor=r.tell()
  rows.append(dict(source=n,root=f['root'],sourceSHA=f['sourceSHA'],file=dest.name,wireSHA=sha(x),size=len(x),pointOffset=off,tableOffset=table,format=f['format'],compressor=f['compressor'],points=f['points'],chunks=f['chunkCount'],rawSHA=sha(q.points.array.tobytes()),externalExact=True,tableReadCursor=cursor,expectedChunkStart=off+8,cursorExact=cursor==off+8))
 except Exception as e:
  rows.append(dict(source=n,root=f['root'],sourceSHA=f['sourceSHA'],file=dest.name,wireSHA=sha(x),size=len(x),pointOffset=off,tableOffset=table,format=f['format'],compressor=f['compressor'],points=f['points'],chunks=f['chunkCount'],externalExact=False,error=type(e).__name__+":"+str(e)))
print(json.dumps(rows,separators=(',',':')))
