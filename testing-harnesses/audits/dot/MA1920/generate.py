"""Bound catalog verifier scratch and test the older exact batching idea."""
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index("func verifyAuthSimilarityCatalog(")
b=s.index("func openVerifiedAuthSimilarityRun(",a)
original=s[a:b]
v=original.replace("func verifyAuthSimilarityCatalog(","func ma1920Verify(")
old="reader := bufio.NewReaderSize(io.TeeReader(f, h), 64<<10)"
assert v.count(old)==1
v=v.replace(old,"""capacity:=64<<10
 if ma1920Mode&1!=0{capacity=scanBufSize(st.Size(),capacity)}
 reader:=bufio.NewReaderSize(io.TeeReader(f,h),capacity)""")
i=v.index("var row [44]byte")
j=v.index("if hex.EncodeToString(h.Sum(nil))",i)
before=v[i:j]
after="""for start:=uint32(0);start<report.Objects;{
   n:=min(uint32((32<<10)/44),report.Objects-start)
   slab,err:=reader.Peek(int(n)*44)
   if err!=nil{return err}
   for i:=uint32(0);i<n;i++{
    row:=slab[44*i:44*(i+1)]
    if binary.LittleEndian.Uint32(row[:4])!=start+i+1 || int64(binary.LittleEndian.Uint64(row[36:]))<0 {
     return errors.New("invalid similarity catalog row")
    }
   }
   reader.Discard(len(slab))
   start+=n
  }
 """
v=v[:i]+"if ma1920Mode&2==0{\n"+before+"}else{\n"+after+"}\n "+v[j:]
i=original.index("\n")
original=original[:i]+"\n if ma1920Mode!=0{return ma1920Verify(f,report)}"+original[i:]
p.write_text(s[:a]+"var ma1920Mode int\n\n"+original+v+s[b:])
