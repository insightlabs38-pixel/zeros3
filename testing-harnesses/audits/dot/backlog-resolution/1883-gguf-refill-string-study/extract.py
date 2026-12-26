import pathlib,sys
s=pathlib.Path(sys.argv[1]).read_text();d=pathlib.Path(sys.argv[2])
a=s.index('var (\n\trepGGErrFormat');z=s.index('// ---- Q9 DRAFT ONLY: model recipe adapter',a)
old=s[a:z];head='package main\nimport("errors";"fmt";"io";"encoding/binary";"math";"math/bits";"sort")\n'
(d/'stock.go').write_text(head+old)
# separate reference names; preserve enum/limits/results types by replacing reader and parse only.
a=old.index('type repGGreader struct');z=old.index('// Port source: zeros3-z3/ggufz3/gguf.go\n// Segment is one piece',a)
new=old[a:z].replace('repGGreader','refGGReader').replace('repGGParse(','refGGParse(').replace('lim repGGLimits) (*repGGFile, error) {','lim repGGLimits, mode int) (*repGGFile, error) {').replace('bpos  int64 // file offset of buf[0]','bpos  int64 // file offset of buf[0]\n\tmode int\n\tsize int64').replace('limit: min(size, lim.MaxMeta)}','limit: min(size, lim.MaxMeta), mode: mode, size: size}')
new=new.replace('want := max(n, 1<<20)','chunk := int64(1<<20)\n\t\tif b.bpos == 0 && len(b.buf)==0 && ((b.mode==2 && b.size<=128<<20) || b.mode==3) {chunk=16<<10}\n\t\tif b.mode==4 {chunk=64<<10}\n\t\twant := max(n, chunk)').replace('nb := make([]byte, want)','var nb []byte\n\t\tif b.mode!=0 && b.mode!=5 && int64(cap(b.buf))>=want {nb=b.buf[:want]} else {nb=make([]byte,want)}')
new=new.replace('skipString(lim repGGLimits, keep int)', 'skipString(lim repGGLimits, keep int, materialize bool)').replace('s, err := b.need(int64(n))\n\t\treturn string(s), err','s, err := b.need(int64(n))\n\t\tif !materialize { return "", err }\n\t\treturn string(s), err').replace('b.skipString(lim, 256)', 'b.skipString(lim, 256, depth == 0 || (b.mode != 5 && b.mode != 6))')
(d/'reference.go').write_text('package main\nimport("fmt";"io";"encoding/binary";"math";"sort")\n'+new)
