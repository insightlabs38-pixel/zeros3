from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) runWhole(');b=s.index('\n// =============================================================================',a)
f=s[a:b]
for old,new in [
 ('feed := func(j int, data []byte, err error) {','feed := func(j int, data []byte, err error, sum *[32]byte) {'),
 ('[32]byte(st.hs.Sum(nil))','[32]byte(st.hs.Sum(sum[:0]))'),
 ('next := int32(0)\n\t\tfor','var sum [32]byte\n\t\tnext := int32(0)\n\t\tfor'),
 ('feed(int(j), data[r], errs[r])','feed(int(j), data[r], errs[r], &sum)'),
 ('defer hw.Done()','defer hw.Done()\n\t\t\tvar sum [32]byte'),
 ('feed(int(jb.j), jb.data, jb.err)','feed(int(jb.j), jb.data, jb.err, &sum)'),
]:
 assert f.count(old)==1,old
 f=f.replace(old,new)
p.write_text(s[:a]+f+s[b:])
