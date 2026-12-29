import pathlib,sys,struct,json,hashlib,subprocess,tempfile
# Independently authored sparse-index producer from 3470; rebuild both exact
# images but preserve the earlier full external-extraction failure.
p=pathlib.Path(__file__).resolve().parent.parent/'3470/index.py';exec(compile(p.read_text().split("a=produce(d/'custom-a.idx')")[0],str(p),'exec'))
a=produce(d/'custom-a.idx');b=produce(d/'custom-b.idx');assert a==b
source=d/'source/sparse.bin';index=d/'custom-a.idx';image=index.read_bytes();external=tar.read_bytes();sb=image[1024:1152];meta=struct.unpack_from('<I',sb,40)[0]*B
# Independently decode the selected inode and packed chunk index.
nid=5;inode=image[meta+nid*32:meta+nid*32+64];size=struct.unpack_from('<Q',inode,8)[0];arg=struct.unpack_from('<I',inode,16)[0];chunk=B<<(arg&31);count=(size+chunk-1)//chunk;assert size==source.stat().st_size==64<<20 and chunk==8192 and arg&32
h=hashlib.sha256();holes=0;used=0;records=[]
for i in range(count):
 off=meta+nid*32+64+i*8;_,dev,block=struct.unpack_from('<HHI',image,off);k=min(chunk,size-i*chunk)
 if block==0xffffffff:assert dev==0;h.update(bytes(k));holes+=1
 else:
  assert dev==1 and block*B+k<=len(external);raw=external[block*B:block*B+k];h.update(raw);used+=k;records.append(dict(logical=i*chunk,physical=block*B,length=k,sha=hashlib.sha256(raw).hexdigest()))
expected=sha(source.read_bytes());assert h.hexdigest()==expected
with tempfile.TemporaryDirectory(dir=d)as tmp:
 out=pathlib.Path(tmp)/'out';out.mkdir();q=subprocess.run([str(base/'zs-erofs3448/root/usr/bin/fsck.erofs'),'--device='+str(tar),'--extract='+str(out),'--no-preserve-owner',str(index)],capture_output=True,check=True)
 restored=(out/'sparse.bin').read_bytes();orig=source.read_bytes();assert len(restored)==66068480 and orig[:len(restored)]==restored and not any(orig[len(restored):]);assert sha(restored+bytes(len(orig)-len(restored)))==expected
 a.update(logical_sha=expected,logical_size=size,exact_raw_index_holes=holes,exact_source_payload_bytes=used,physical_records=records,external_fsck_exit=q.returncode,external_extracted_prefix=len(restored),external_omitted_trailing_zero_bytes=len(orig)-len(restored),raw_logical_bytes_equal=True,external_full_extraction_equal=False)
print(json.dumps(a,indent=2))
