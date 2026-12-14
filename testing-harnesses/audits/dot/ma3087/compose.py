import difflib,sys
from pathlib import Path
owner,namespace=map(Path,sys.argv[1:3])
s=namespace.read_text()
i=s.index("func (t *nsTable) iterFirst(")
j=s.index("\nfunc (it *nsTableIter) load()",i)
old=s[i:j]
sep="\n\tif t == nil"
assert old.count(sep)==1 and old.count("return it")==5
mid=old.split(sep,1)[1].replace("return it","return")
s=s[:i]+"""func (t *nsTable) iterFirst(from string, share bool) *nsTableIter {
    it:=&nsTableIter{t:t}
    it.resetFrom(from,share)
    return it
}

// resetFrom discards the previous row, page and error. Only the
// request-private key capacity survives a reposition.
func (it *nsTableIter) resetFrom(from string,share bool) {
    t:=it.t
    *it=nsTableIter{t:t,key:it.key[:0]}
    if t == nil"""+mid+s[j:]
a="v.base = v.base.t.iter(k)"
assert s.count(a)==1
s=s.replace(a,"v.base.resetFrom(k,false)")
Path(sys.argv[3]).write_text(s)
