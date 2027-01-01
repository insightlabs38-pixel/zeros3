import pathlib,sys,hashlib,difflib
p=pathlib.Path(sys.argv[1]);b=p.read_bytes();assert hashlib.sha1(b'blob '+str(len(b)).encode()+b'\0'+b).hexdigest()=='3f1561c4500a972652d94a89d621b5d12eca2a33'
old=b.decode();s=old
a=s.index('func (s *Store) RecordsCommit(');z=s.index('// ---- differences',a)
part=s[a:z];needle='\t\tfor have && it.key < o.Key {\n\t\t\thave = it.next()\n\t\t}'
assert part.count(needle)==1
part=part.replace(needle,'''\t\tif have && it.key < o.Key {
\t\t\thave = it.next()
\t\t\tif have && it.key < o.Key {
\t\t\t\thave = it.nextVerifiedAtLeast(o.Key)
\t\t\t}
\t\t}''')
s=s[:a]+part+s[z:]
# Insert beside the iterator (not a new wire or global index).
a=s.index('func (it *ftIter) next() bool {')
s=s[:a]+'''// nextVerifiedAtLeast advances within already parsed leaves without skipping
// verification of any intervening leaf. The ordinary iterator still yields
// the next qualifying row and eagerly loads its successor as before. Views
// with overlay sources retain the ordinary merge iterator.
func (it *ftIter) nextVerifiedAtLeast(key string) bool {
\tif it.v.delta != nil || len(it.v.runs) != 0 {
\t\tfor it.next() {
\t\t\tif it.key >= key {
\t\t\t\treturn true
\t\t\t}
\t\t}
\t\treturn false
\t}
\tc := &it.cur
\tfor c.valid() {
\t\tf := c.top()
\t\tif f.n.keys[f.i] >= key {
\t\t\treturn it.next()
\t\t}
\t\ti, _ := slices.BinarySearch(f.n.keys[f.i:], key)
\t\tf.i += i
\t\tif f.i < len(f.n.keys) {
\t\t\treturn it.next()
\t\t}
\t\tc.settle()
\t}
\treturn false
}

'''+s[a:]
pathlib.Path(__file__).with_name('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
