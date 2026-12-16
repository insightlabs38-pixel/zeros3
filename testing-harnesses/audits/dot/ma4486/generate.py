import sys
from pathlib import Path
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('func repReadObject(')
j=s.index('\n// repScanIndex',i)
part=s[i:j]
needle='\tif size < 0 || (declared >= 0 && size != declared) {'
assert part.count(needle)==1
part=part.replace(needle,'''	return repReadSizedObject(src,id,declared,max,size)
}

// repReadSizedObject is repReadObject after the caller has already resolved
// the member length. The returned bytes still match the address and declaration.
func repReadSizedObject(src repSource,id [32]byte,declared,max,size int64)([]byte,error){
'''+needle)
s=s[:i]+part+s[j:]
i=s.index('func (c *repCall) sstMember(')
j=s.index('\n// repSCsstParsed',i)
part=s[i:j]
a='return repReadObject(c.env.Src, id, c.Rep.Members[i].Size, c.env.Limits.norm().MaxWhole)'
assert part.count(a)==1
part=part.replace(a,'return repReadSizedObject(c.env.Src, id, c.Rep.Members[i].Size, c.env.Limits.norm().MaxWhole,n)')
b.write_text(s[:i]+part+s[j:])
