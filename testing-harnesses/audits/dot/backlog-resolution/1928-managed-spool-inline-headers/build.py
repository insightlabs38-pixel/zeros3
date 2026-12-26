import pathlib,sys,re,difflib
base=pathlib.Path(sys.argv[1]).read_text(); d=pathlib.Path(sys.argv[2])
a=base.index('type repIXsortRef struct {'); z=base.index('// RefSpool stages sorted references.',a)
# Stop after the native CopySorted, not before subsequent unrelated code.
end=base.index('\n}',base.index('s.index = nil\n\treturn nil',base.index('func (s *repIXSortedRefSpool) CopySorted')))+2
stock=base[a:end]
mapping={'repIXsortRef':'stockSortRef1928','repIXSortedRefSpool':'stockSortedSpool1928','repIXNewSortedRefSpool':'stockNewSortedSpool1928','repIXrunCursor':'stockRunCursor1928','repIXrunHeap':'stockRunHeap1928'}
stock=re.sub(r'\b('+'|'.join(mapping)+r')\b', lambda m:mapping[m.group()],stock)
trace=pathlib.Path('/tmp/zs-resume/studies/1892/stock_oracle_test.go').read_text()
trace=trace[trace.index('func traceCLEncode1892'):].replace('1892','1928')
(d/'stock_oracle_test.go').write_text('package main\nimport("bufio";"container/heap";"encoding/binary";"fmt";"io";"os";"path/filepath";"sort";"slices";"cmp")\n'+stock+'\n'+trace)
s=base
old='''\tvar buf []byte
\tfor _, x := range s.index {
\t\tvar h [30]byte
\t\tbinary.LittleEndian.PutUint64(h[:], uint64(x.pos))
\t\tbinary.LittleEndian.PutUint64(h[8:], uint64(x.fileOff))
\t\tbinary.LittleEndian.PutUint64(h[16:], uint64(x.seq))
\t\tbinary.LittleEndian.PutUint32(h[24:], x.n)
\t\th[28], h[29] = x.stream, x.class
\t\tif _, e = w.Write(h[:]); e != nil {
\t\t\treturn e
\t\t}'''
new='''\t// Private run rows use the narrow layout when every ordered key fits.
\t// Wide coordinates retain the original full-width row encoding.
\tnarrow := true
\tfor _, x := range s.index {
\t\tif uint64(x.pos) > uint64(^uint32(0)) || uint64(x.fileOff) > uint64(^uint32(0)) || uint64(x.seq) > uint64(^uint32(0)) {
\t\t\tnarrow = false
\t\t\tbreak
\t\t}
\t}
\twidth := byte(30)
\tif narrow {
\t\twidth = 18
\t}
\tif e = w.WriteByte(width); e != nil {
\t\treturn e
\t}
\tvar buf []byte
\tfor _, x := range s.index {
\t\tvar h [30]byte
\t\tif narrow {
\t\t\tbinary.LittleEndian.PutUint32(h[:], uint32(x.pos))
\t\t\tbinary.LittleEndian.PutUint32(h[4:], uint32(x.fileOff))
\t\t\tbinary.LittleEndian.PutUint32(h[8:], uint32(x.seq))
\t\t\tbinary.LittleEndian.PutUint32(h[12:], x.n)
\t\t\th[16], h[17] = x.stream, x.class
\t\t} else {
\t\t\tbinary.LittleEndian.PutUint64(h[:], uint64(x.pos))
\t\t\tbinary.LittleEndian.PutUint64(h[8:], uint64(x.fileOff))
\t\t\tbinary.LittleEndian.PutUint64(h[16:], uint64(x.seq))
\t\t\tbinary.LittleEndian.PutUint32(h[24:], x.n)
\t\t\th[28], h[29] = x.stream, x.class
\t\t}
\t\tif _, e = w.Write(h[:width]); e != nil {
\t\t\treturn e
\t\t}'''
assert s.count(old)==1;s=s.replace(old,new)
old='''type repIXrunCursor struct {
\tf   *os.File
\tr   *bufio.Reader
\tref repIXsortRef
}'''
new='''type repIXrunCursor struct {
\tf   *os.File
\tr   *bufio.Reader
\tref repIXsortRef
\twidth byte
}'''
assert s.count(old)==1;s=s.replace(old,new)
old='''\tvar h [30]byte
\tif _, e := io.ReadFull(c.r, h[:]); e != nil {
\t\treturn e
\t}
\tc.ref = repIXsortRef{pos: int64(binary.LittleEndian.Uint64(h[:])), fileOff: int64(binary.LittleEndian.Uint64(h[8:])), seq: int64(binary.LittleEndian.Uint64(h[16:])), n: binary.LittleEndian.Uint32(h[24:]), stream: h[28], class: h[29]}'''
new='''\tvar h [30]byte
\tif _, e := io.ReadFull(c.r, h[:c.width]); e != nil {
\t\treturn e
\t}
\tif c.width == 18 {
\t\tc.ref = repIXsortRef{pos: int64(binary.LittleEndian.Uint32(h[:])), fileOff: int64(binary.LittleEndian.Uint32(h[4:])), seq: int64(binary.LittleEndian.Uint32(h[8:])), n: binary.LittleEndian.Uint32(h[12:]), stream: h[16], class: h[17]}
\t} else {
\t\tc.ref = repIXsortRef{pos: int64(binary.LittleEndian.Uint64(h[:])), fileOff: int64(binary.LittleEndian.Uint64(h[8:])), seq: int64(binary.LittleEndian.Uint64(h[16:])), n: binary.LittleEndian.Uint32(h[24:]), stream: h[28], class: h[29]}
\t}'''
assert s.count(old)==1;s=s.replace(old,new)
old='''\t\tcursors = append(cursors, c)
\t\tif e = c.next(); e != nil {'''
new='''\t\tcursors = append(cursors, c)
\t\tc.width, e = c.r.ReadByte()
\t\tif e != nil {
\t\t\treturn e
\t\t}
\t\tif c.width != 18 && c.width != 30 {
\t\t\treturn repIXbad("sorted reference run width")
\t\t}
\t\tif e = c.next(); e != nil {'''
assert s.count(old)==1;s=s.replace(old,new)
(d/'native.patch').write_text(''.join(difflib.unified_diff(base.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
