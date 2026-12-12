"""Add parity capture to the complete verifier for a native test-only A/B."""
from pathlib import Path
import sys
p=Path(sys.argv[1])
s=p.read_text()
i=s.index("func verifyPackFileSeed(")
j=s.index("// verifyPackExact",i)
v=s[i:j]
line,v=v.split("\n",1)
head=line.replace("verifyPackFileSeed(","ma1882VerifyPackWithCapture(").replace("seed bool)", "seed bool, capture io.Writer)")
v=v.replace("r := bufio.NewReaderSize(io.TeeReader(io.LimitReader(f, info.size-packFooterSize), body), scanBufSize(info.size, 1<<20))", """var sink io.Writer = body
 if capture != nil {
  sink = io.MultiWriter(body, capture)
 }
 r := bufio.NewReaderSize(io.TeeReader(io.LimitReader(f, info.size-packFooterSize), sink), scanBufSize(info.size, 1<<20))""")
v=v.replace("return info, entries, firstDamage", """if capture != nil && firstDamage == nil {
  if _, err := io.CopyN(capture, f, packFooterSize); err != nil {
   return info, nil, err
  }
 }
 return info, entries, firstDamage""")
wrapper=line+"\n return ma1882VerifyPackWithCapture(path,accept,damaged,seed,nil)\n}\n\n"
s=s[:i]+wrapper+head+"\n"+v+s[j:]
p.write_text(s)
