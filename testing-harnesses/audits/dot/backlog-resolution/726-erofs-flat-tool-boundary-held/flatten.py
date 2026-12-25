"""Healthy 512-byte EROFS single flattened-device reference with 4KiB primary alignment.
Only accept this exact official tar-index format: one extra device, no SB checksum, simple 32-bit addresses;
preserve all inode/device metadata except primary block count and device base address.
"""
from pathlib import Path
import hashlib,json,struct,sys
B=4096
def make(inp,out):
 out.mkdir(parents=True,exist_ok=True)
 idx=bytearray((inp/'index.erofs').read_bytes());orig=bytes(idx)
 assert struct.unpack_from('<I',idx,1024)[0]==0xe0f5e1e2
 feature=struct.unpack_from('<I',idx,1032)[0];assert feature==2 and idx[1024+12]==9
 assert struct.unpack_from('<I',idx,1028)[0]==0 and len(idx)%512==0
 prim=struct.unpack_from('<I',idx,1024+36)[0];assert prim==len(idx)//512
 extra,slot=struct.unpack_from('<HH',idx,1024+0x56);assert extra==1
 slot*=128;assert slot>=1024+128 and slot+128<=len(idx)
 blocks,base=struct.unpack_from('<II',idx,slot+64);assert base==prim
 tar=json.loads((inp/'plan.json').read_text());assert blocks*512<=tar['size'] and tar['size']-blocks*512<=B and tar['size']%B==0
 assert all(f['off']+f['size']<=blocks*512 for f in tar['files'])
 with (inp/'headers.tar').open('rb') as h:h.seek(blocks*512);assert not any(h.read())
 prefix=(len(idx)+B-1)//B*B;idx.extend(bytes(prefix-len(idx)))
 struct.pack_into('<I',idx,1024+36,prefix//512);struct.pack_into('<I',idx,slot+68,prefix//512)
 blob=(inp/'metadata.bin').read_bytes();rows=[]
 plan={'size':prefix+tar['size'],'metadata':[],'files':[],'directories':tar['directories'],'prefix':prefix,'index_sha256':hashlib.sha256(orig).hexdigest(),'modified_index_sha256':hashlib.sha256(idx).hexdigest(),'original_primary_blocks':prim,'extra_blocks':blocks}
 with (out/'metadata.bin').open('wb') as f:
  for off in range(0,prefix,B):
   b=idx[off:off+B];rows.append({'off':off,'source_off':f.tell(),'n':B,'sha256':hashlib.sha256(b).hexdigest()});f.write(b)
  for row in tar['metadata']:
   b=blob[row['source_off']:row['source_off']+row['n']];assert hashlib.sha256(b).hexdigest()==row['sha256']
   rows.append({'off':prefix+row['off'],'source_off':f.tell(),'n':len(b),'sha256':row['sha256']});f.write(b)
 plan['metadata']=rows
 for f in tar['files']:plan['files'].append({**f,'off':prefix+f['off']})
 (out/'plan.json').write_text(json.dumps(plan,separators=(',',':'),ensure_ascii=False)+'\n')
 (out/'aligned-index.erofs').write_bytes(idx)
 # Controlled header-only sparse image to prove official reader recognizes
 # flattened metadata geometry before any native file-body experiment.
 body=(out/'metadata.bin').read_bytes()
 with (out/'flat-headers.erofs').open('wb') as f:
  f.truncate(plan['size'])
  for r in rows:f.seek(r['off']);f.write(body[r['source_off']:r['source_off']+r['n']])
 print(out.name,'original index',len(orig),'aligned prefix',prefix,'flat logical size',plan['size'],'metadata',len(body))
if __name__=='__main__':make(Path(sys.argv[1]),Path(sys.argv[2]))
