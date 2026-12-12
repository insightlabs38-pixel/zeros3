"""Test-only parity buffers and single prefix/full SHA pass; format unchanged."""
from pathlib import Path
import sys
p=Path(sys.argv[1])
s=p.read_text()
a=s.index("func encodePackParity(")
b=s.index("\nfunc recoverPackParity(",a)
v=s[a:b]
def sub(old,new):
 global v
 assert v.count(old)==1,old
 v=v.replace(old,new)
sub("sideHash, fullHash, bodyHash := sha256.New(), sha256.New(), sha256.New()","""sideHash,fullHash:=sha256.New(),sha256.New()
 var bodyHash hash.Hash
 if ma1878Mode&2==0{bodyHash=sha256.New()}
 var bodyDigest []byte""")
sub("original, parity := make([]byte, packParityBlock), make([]byte, packParityBlock)","""capacity:=int64(packParityBlock)
 if ma1878Mode&1!=0{capacity=min(max(size,0),capacity)}
 original,parity:=make([]byte,capacity),make([]byte,capacity)
 var checksumBuf [packParityMembers*sha256.Size]byte""")
sub("checksums := make([]byte, 0, members*sha256.Size)","""checksums:=checksumBuf[:0]
  if ma1878Mode&1==0{checksums=make([]byte,0,members*sha256.Size)}""")
sub("""fullHash.Write(block)
			bodyHash.Write(block[:min(int64(len(block)), max(0, size-packFooterSize-off-pos))])""","""prefix:=min(int64(len(block)),max(0,size-packFooterSize-off-pos))
   if bodyHash!=nil{
    fullHash.Write(block)
    bodyHash.Write(block[:prefix])
   }else{
    fullHash.Write(block[:prefix])
    if prefix<int64(len(block)){
     // Sum does not change the state. Capture the body prefix exactly
     // once and then feed the existing footer bytes into the same hash.
     if bodyDigest==nil{bodyDigest=fullHash.Sum(nil)}
     fullHash.Write(block[prefix:])
    }
   }""")
sub("if hex.EncodeToString(bodyHash.Sum(nil)) != bodySHA {","""if bodyHash!=nil {bodyDigest=bodyHash.Sum(nil)}else if bodyDigest==nil{bodyDigest=fullHash.Sum(nil)}
 if hex.EncodeToString(bodyDigest)!=bodySHA{""")
s=s[:a]+"var ma1878Mode int\n\n"+v+s[b:]
a=s.index("func recoverPackParity(")
b=s.index("// stagePackParityOutput",a)
v=s[a:b]
sub("stripe, parity := make([]byte, packParityStripe), make([]byte, packParityBlock)","""stripeCap,parityCap:=int64(packParityStripe),int64(packParityBlock)
 if ma1878Mode&1!=0{stripeCap,parityCap=min(stripeCap,size),min(parityCap,size)}
 stripe,parity:=make([]byte,stripeCap),make([]byte,parityCap)""")
p.write_text(s[:a]+v+s[b:])
