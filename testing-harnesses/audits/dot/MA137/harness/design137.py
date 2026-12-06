from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
mode=sys.argv[3].split('-')
if "lean" in mode:
 old='packWriteBufs     = 8'
 assert s.count(old)==1
 s=s.replace(old,'packWriteBufs     = 4')
if "elastic" in mode:
 a=s.index('type packWriter struct {')
 b=s.index('\nconst (',a)
 x=s[a:b]
 assert 'async' in x
 s=s[:a]+x.replace('type packWriter struct {','type packWriter struct {\n\tborrowed int // producer-owned buffers acquired for this writer')+s[b:]
 a=s.index('func (w *packWriter) startAsync()')
 b=s.index('\nfunc (w *packWriter) firstErr',a)
 x=s[a:b]
 old='''\tfor range packWriteBufs - 1 {
\t\tw.free <- packWBufPool.Get().(*packWBuf)
\t}'''
 assert x.count(old)==1
 s=s[:a]+x.replace(old,'\tw.borrowed=1 // cur was acquired before any pipeline work')+s[b:]
 a=s.index('func (w *packWriter) submit()')
 b=s.index('\nfunc (w *packWriter) Write(',a)
 x=s[a:b]
 assert x.count('w.cur = <-w.free')==1
 x=x.replace('w.cur = <-w.free','w.cur = w.takeBuffer()')
 s=s[:a]+x+'''\n// takeBuffer prefers a recycled span, then grows the ring up to the
// existing hard cap. Only the producer updates the acquisition count.
func(w *packWriter) takeBuffer()*packWBuf {
 select {case b:=<-w.free:return b;default:}
 if w.borrowed<packWriteBufs{
  w.borrowed++
  return packWBufPool.Get().(*packWBuf)
 }
 return <-w.free
}
'''+s[b:]
Path(sys.argv[2]).write_text(s)
