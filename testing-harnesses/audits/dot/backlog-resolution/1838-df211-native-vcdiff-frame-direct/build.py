from pathlib import Path
import sys,subprocess
s=Path(sys.argv[1]).read_text()
a=s.index('func (w *patchMade) append(')
b=s.index('\n// run writes the patch',a)
new='''\
func (w *patchMade) append(out []byte, plain bool, begun *[3]bool) []byte {
  ind, packed := byte(0), byte(0)
  if w.srcN > 0 { ind |= vcdSource }
  if w.fresh && !plain { ind |= vcdAdler }
  var sizes [3]int
  var start [3]bool
  total := 0
  for i := range sizes {
    sizes[i]=len(w.raw[i])
    if w.xz[i]!=nil {
      packed |= 1<<i
      sizes[i] = max(1,(bits.Len64(uint64(len(w.raw[i])))+6)/7)+len(w.xz[i])
      if !begun[i] { start[i]=true; begun[i]=true; sizes[i]+=len(patchXZHead) }
    }
    total+=sizes[i]
  }
  var h [48]byte
  head:=append(vcdAppend(h[:0],w.n),packed)
  for _, n:=range sizes { head=vcdAppend(head,int64(n)) }
  if ind&vcdAdler!=0 { head=binary.BigEndian.AppendUint32(head,w.adler) }
  out=append(out,ind)
  if w.srcN>0 { out=vcdAppend(vcdAppend(out,w.srcN),w.src) }
  out=vcdAppend(out,int64(len(head)+total))
  out=slices.Grow(out,len(head)+total)
  out=append(out,head...)
  for i:=range sizes {
    if w.xz[i]==nil {out=append(out,w.raw[i]...);continue}
    out=vcdAppend(out,int64(len(w.raw[i])))
    if start[i] {out=append(out,patchXZHead...)}
    out=append(out,w.xz[i]...)
  }
  return out
}
'''
Path(sys.argv[2]).write_text(s[:a]+new+s[b:])
subprocess.run(['gofmt','-w',sys.argv[2]],check=True)
