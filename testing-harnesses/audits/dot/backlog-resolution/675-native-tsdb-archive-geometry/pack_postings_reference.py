"""Complete exact page carrier: independent column groups plus postings delta groups."""
import gzip,hashlib,struct,sys
from pathlib import Path
import reference as r,paged_reference as p,postings_reference as pr
def main(path,rows_per_page=128,posts_per_page=8):
 b=Path(path).read_bytes();ser,li,po,lo,symbols,rows,post,offs=r.parse(b)
 gz=lambda x:gzip.compress(x,mtime=0);pieces=[]
 def append(a,z,enc,typ):
  if z>a:pieces.append((a,b[a:z],enc,typ))
 append(0,ser,gz(b[:ser]),0)
 for at in range(0,len(rows),rows_per_page):
  a=ser if at==0 else rows[at][0]*16
  z=li if at+rows_per_page>=len(rows) else rows[at+rows_per_page][0]*16
  enc=p.encode(rows[at:at+rows_per_page],a,z,gz);assert p.decode(enc)==b[a:z];append(a,z,enc,1)
 append(li,po,gz(b[li:po]),0)
 for at in range(0,len(offs),posts_per_page):
  a=po if at==0 else offs[at][0]
  z=lo if at+posts_per_page>=len(offs) else offs[at+posts_per_page][0]
  delta=pr.encode(b,a,z,offs[at:at+posts_per_page]);assert pr.decode(delta)==b[a:z];append(a,z,gz(delta),2)
 append(lo,len(b),gz(b[lo:]),0)
 assert b"".join(raw for a,raw,e,t in pieces)==b
 h=b"DOTTSDB1"+struct.pack(">QI",len(b),len(pieces))+hashlib.sha256(b).digest()
 start=len(h)+len(pieces)*65;payload=bytearray();directory=bytearray()
 for off,raw,enc,typ in pieces:
  directory.extend(struct.pack(">QQQQB",off,len(raw),start+len(payload),len(enc),typ)+hashlib.sha256(raw).digest());payload.extend(enc)
 out=h+directory+payload;path=Path(path+f".dotpages-{rows_per_page}-post")
 path.write_bytes(out);print("pages",len(pieces),"bytes",len(out),"sha256",hashlib.sha256(out).hexdigest())
if __name__=="__main__":main(sys.argv[1])
