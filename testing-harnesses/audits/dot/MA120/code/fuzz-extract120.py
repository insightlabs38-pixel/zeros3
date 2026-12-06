"""Build a minimal fuzz binary from the actual source bodies and constants."""
from pathlib import Path
import re,sys
old,new,dest=map(Path,sys.argv[1:])
a,b=old.read_text(),new.read_text()
def upto(s,start,end):
    i=s.index(start)
    j=s.index(end,i)+len(end)
    return s[i:j]
def fn(s,name):
    return upto(s,"func "+name+"(","\n}\n")
parts=["package main\nimport \"math\"\n",
       upto(b,"const (\n\trepCLTModule = iota","\n)"),
       upto(b,"const (\n\trepCLCTypeDefOrRef = iota","\n)"),
       upto(b,"type repCLcodedDef struct","\n}"),
       upto(b,"var repCLcoded =","\n}"),
       upto(b,"var repCLReverseTagEncoding =","\n}()"),
       fn(b,"repCLEncodeCoded"),fn(b,"repCLDecodeCoded"),
       fn(a,"repCLEncodeCoded").replace("func repCLEncodeCoded(","func repCLEncodeCodedBefore120(",1),
       fn(a,"repCLDecodeCoded").replace("func repCLDecodeCoded(","func repCLDecodeCodedBefore120(",1)]
dest.write_text("\n".join(parts))
