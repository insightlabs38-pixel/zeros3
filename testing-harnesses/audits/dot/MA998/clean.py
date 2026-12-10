from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
a=s.index('func exeNormalize(')
b=s.index('// exeRestore rewrites',a)
r=s[a:b]
def edit(o,n):
 global r
 assert r.count(o)==1,o
 r=r.replace(o,n)
edit('var spans [][2]int64 // rewritten instructions, region indexes [candidate, slot end)','rs := exeRestartBuilder{offsets: make([]uint16, (r.size+exeBlock-1)/exeBlock)}')
edit('spans = append(spans, [2]int64{i, slot + 4})','rs.add(i, slot+4)')
edit('t.restart = append(t.restart, exeRestarts(spans, r.size))','rs.flush()\n\t\tt.restart = append(t.restart, rs.offsets)')
r+='''// exeRestartBuilder constructs the same offsets as exeRestarts without storing
// one record per rewritten instruction. A boundary moves if it lies strictly
// between a rewritten instruction's start and its end plus look-back.
type exeRestartBuilder struct {
 offsets []uint16
 start, end int64
}
func (r *exeRestartBuilder) add(start, end int64) {
 end += exeLookBack
 if r.end != 0 && start < r.end {
  r.end = max(r.end, end)
  return
 }
 r.flush()
 r.start, r.end = start, end
}
func (r *exeRestartBuilder) flush() {
 if r.end == 0 { return }
 // The stock span cursor consumes the interval during the first advance.
 // Later boundaries in the same interval therefore do not revisit it.
 i := r.start/exeBlock + 1
 if i < int64(len(r.offsets)) && i*exeBlock < r.end {
  r.offsets[i] = uint16(min(r.end-i*exeBlock, 0xffff))
 }
 r.start, r.end = 0, 0
}

'''
(p/'source'/'zeros3.go').write_text(s[:a]+r+s[b:])
