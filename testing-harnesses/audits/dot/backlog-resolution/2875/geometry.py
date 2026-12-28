import hashlib,json,zlib,pathlib,sys,statistics,tarfile,io
p=pathlib.Path(sys.argv[1]);raw=p.read_bytes();remaining=raw;rows=[];plain_parts=[];off=0;total=0
while remaining:
 d=zlib.decompressobj(31);b=d.decompress(remaining,(64<<20)-total+1);assert d.eof and not d.unconsumed_tail;last=d.unused_data;used=len(remaining)-len(last);assert used>0
 total+=len(b);assert total<64<<20
 rows.append({"offset":off,"stored":used,"decoded":len(b),"sha256":hashlib.sha256(remaining[:used]).hexdigest(),"flags":remaining[3]})
 plain_parts.append(b);off+=used;remaining=last
plain=b"".join(plain_parts)
with tarfile.open(fileobj=io.BytesIO(plain),mode="r:") as t: entries=t.getmembers()
print(json.dumps({"member_count":len(rows),"members":rows,"compressed_sha256":hashlib.sha256(raw).hexdigest(),"plain_sha256":hashlib.sha256(plain).hexdigest(),"stored":len(raw),"plain":len(plain),"empty":sum(x["decoded"]==0 for x in rows),"tar_entries":len(entries),"bytes_by_min_stored":{str(th):sum(x["stored"] for x in rows if x["stored"]>=th) for th in [1024,4096,16384,32768,65536,131072]}},indent=2))
