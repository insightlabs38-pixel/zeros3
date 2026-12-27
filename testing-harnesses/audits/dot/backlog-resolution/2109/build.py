import pathlib,hashlib,difflib
p=pathlib.Path('/tmp/zs-base219/zeros3.go');s=p.read_text();assert hashlib.sha256(s.encode()).hexdigest()=='f8b8e0af53b5e770a3e36fe67455d721fe5b37a4791f91b03f738bf3cfb62890'
a=s.index('func (d *authDeltaBody) prefetchFrames(');b=s.index('// dict rebuilds',a);f=s[a:b]
start=s.index('func (d *authDeltaBody) ReadAt(',b);end=s.index('// execRaw writes',start)
stock='package main\nimport("sort";"sync";"sync/atomic";"io")\n'+f.replace('prefetchFrames(', 'stockPrefetchFrames2109(',1)+s[start:end].replace('ReadAt(', 'stockReadAt2109(',1).replace('d.prefetchFrames(', 'd.stockPrefetchFrames2109(')
old='''\tvar jobs []job
\tfor k := sort.SearchInts(d.pf, lo);'''
new='''\tvar jobs []job
\t// Defer reading the first candidate until a second eligible frame is
\t// found. Singletons are decoded by the ordinary verified reader.
\tfirst := -1
\tread := func(i int) bool {
\t\tf := d.hdr.frames[i]
\t\tbuf := make([]byte, f.plen)
\t\tif _, err := d.blob.ReadAt(buf, f.poff); err != nil && !(err == io.EOF && int64(len(buf)) == f.plen) {
\t\t\treturn false
\t\t}
\t\tjobs = append(jobs, job{i: i, buf: buf})
\t\treturn true
\t}
\tfor k := sort.SearchInts(d.pf, lo);'''
assert old in f
g=f.replace(old,new,1).replace('\n\t\tf := d.hdr.frames[i]\n\t\tif d.frames[i]', '\n\t\tif d.frames[i]',1)
old='''\t\tbuf := make([]byte, f.plen)
\t\tif _, err := d.blob.ReadAt(buf, f.poff); err != nil && !(err == io.EOF && int64(len(buf)) == f.plen) {
\t\t\treturn
\t\t}
\t\tjobs = append(jobs, job{i: i, buf: buf})
'''
new='''\t\tif first < 0 {
\t\t\tfirst = i
\t\t\tcontinue
\t\t}
\t\tif len(jobs) == 0 && !read(first) {
\t\t\treturn
\t\t}
\t\tif !read(i) {
\t\t\treturn
\t\t}
'''
assert old in g;g=g.replace(old,new,1)
t=s[:a]+g+s[b:];d=pathlib.Path(__file__).parent
(d/'native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(keepends=True),t.splitlines(keepends=True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
(d/'stock_oracle_test.go').write_text(stock)
