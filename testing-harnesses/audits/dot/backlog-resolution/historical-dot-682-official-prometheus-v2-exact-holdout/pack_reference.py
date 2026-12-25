"""Generate exact self-describing, independently SHA-checked test-only pages."""
import gzip,hashlib,struct,sys
from pathlib import Path
import reference as r, paged_reference as p
def main(path,n):
 b=Path(path).read_bytes();ser,li,*_,rows,post,offs=r.parse(b)
 gz=lambda v:gzip.compress(v,mtime=0)
 pieces=[(0,b[:ser],gz(b[:ser]),0)]
 for at in range(0,len(rows),n):
  a=ser if at==0 else rows[at][0]*16
  z=li if at+n>=len(rows) else rows[at+n][0]*16
  raw=b[a:z];enc=p.encode(rows[at:at+n],a,z,gz);assert p.decode(enc)==raw
  pieces.append((a,raw,enc,1))
 pieces.append((li,b[li:],gz(b[li:]),0))
 # header=magic, original size, directory count, original SHA
 h=b"DOTTSDB1"+struct.pack(">QI",len(b),len(pieces))+hashlib.sha256(b).digest()
 start=len(h)+len(pieces)*65;payload=bytearray();directory=bytearray()
 for off,raw,enc,typ in pieces:
  directory.extend(struct.pack(">QQQQB",off,len(raw),start+len(payload),len(enc),typ)+hashlib.sha256(raw).digest())
  payload.extend(enc)
 out=h+directory+payload
 dest=Path(path+f".dotpages-{n}");dest.write_bytes(out)
 print("pages",n,"bytes",len(out),"sha256",hashlib.sha256(out).hexdigest(),flush=True)
if __name__=="__main__":main(sys.argv[1],int(sys.argv[2]))
