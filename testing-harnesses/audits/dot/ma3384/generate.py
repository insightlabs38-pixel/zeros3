from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
p='func (k *segSink) Put(sum [32]byte, chunk []byte) error {'
assert s.count(p)==1
s=s.replace(p,'''func (k *segSink) Put(sum [32]byte, chunk []byte) error {
    return k.put(sum,chunk,k.own!=nil)
}
func (k *segSink) put(sum [32]byte, chunk []byte, owned bool) error {''')
i=s.index('func (k *segSink) put(')
j=s.index('// Flush makes',i)
v=s[i:j]
assert v.count('if k.own == nil {')==1
s=s[:i]+v.replace('if k.own == nil {','if !owned {')+s[j:]
p='func (k *componentSink) add(sum [32]byte, data []byte) error {'
assert s.count(p)==1
s=s.replace(p,'''var ma3384Owned atomic.Bool

'''+p)
p='return k.seg.Put(sum, data)'
assert s.count(p)==1
s=s.replace(p,'''// Only the importer calls this with its own fresh, digest-verified slice.
        return k.seg.put(sum,data,ma3384Owned.Load())''')
b.write_text(s)
