"""Independent GPT reader for native-produced regular raw images only."""
import hashlib,struct,sys,uuid,zlib
p,sector,sha1,sha2,whole=sys.argv[1:];sector=int(sector)
with open(p,"rb") as f:data=f.read()
def sha(x):return hashlib.sha256(x).hexdigest()
assert sha(data)==whole and len(data)%sector==0
total=len(data)//sector
assert data[510:512]==b"\x55\xaa" and data[450]==0xee
assert struct.unpack_from("<II",data,454)==(1,min(total-1,0xffffffff))
def read_header(lba):
 raw=data[lba*sector:(lba+1)*sector]
 sig,revision,n,crc,reserved,self_lba,other,first,last,guid,array,count,size,entries_crc=struct.unpack_from("<8sIIIIQQQQ16sQIII",raw)
 assert sig==b"EFI PART" and revision==0x10000 and n==92 and reserved==0 and self_lba==lba
 chk=bytearray(raw[:n]);chk[16:20]=bytes(4);assert zlib.crc32(chk)==crc
 assert count==128 and size==128
 rows=data[array*sector:array*sector+count*size];assert zlib.crc32(rows)==entries_crc and len(rows)==count*size
 return self_lba,other,first,last,uuid.UUID(bytes_le=guid),array,rows
a,b=read_header(1),read_header(total-1)
assert a[1]==total-1 and b[1]==1 and a[2:5]==b[2:5] and a[6]==b[6]
assert a[5]==2 and b[5]==total-1-16384//sector
expected=[(1<<20,9<<20,"source-volume",sha1),(12<<20,14<<20,"object-資料",sha2)]
for i,(start,end,name,hashval) in enumerate(expected):
 typ,ident,lo,hi,attrs,encoded=struct.unpack_from("<16s16sQQQ72s",a[6],i*128)
 assert uuid.UUID(bytes_le=typ)==uuid.UUID("0fc63daf-8483-4772-8e79-3d69d8477de4")
 assert uuid.UUID(bytes_le=ident).int and attrs==0 and lo*sector==start and (hi+1)*sector==end
 assert encoded.decode("utf-16-le").rstrip("\0")==name and sha(data[start:end])==hashval
assert not any(a[6][256:])
print(f"sector={sector} complete SHA and both CRCs, table copies, exact 2 partition bodies/names PASS")
