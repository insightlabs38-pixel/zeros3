import hashlib,sys
from pathlib import Path
blob=Path(sys.argv[1]).read_bytes()
assert hashlib.sha1(b"blob "+str(len(blob)).encode()+b"\0"+blob).hexdigest()=="5b26f4bbe9120694084db55cb7cb761681b8af66"
s=blob.decode()
i=s.index("func (t *nsTable) iter(")
j=s.index("\nfunc (it *nsTableIter) load()",i)
initial=s[i:j]
assert initial.count("return it")==5
mid=initial.split("\n\tif t == nil",1)[1].replace("return it","return")
s=s[:i]+"""func (t *nsTable) iter(from string) *nsTableIter {
	it := &nsTableIter{t: t}
	it.resetFrom(from)
	return it
}

// resetFrom discards the old row and page; only the private key scratch
// survives a seek. It still uses the ordinary checked page-loading path.
func (it *nsTableIter) resetFrom(from string) {
	t := it.t
	*it = nsTableIter{t: t, key: it.key[:0]}
	if t == nil"""+mid+s[j:]
a="v.base = v.base.t.iter(k)"
assert s.count(a)==1
s=s.replace(a,"v.base.resetFrom(k)")
Path(sys.argv[2]).write_text(s)
