from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
mode=sys.argv[3].split('-')
if "lazy" in mode:
 a=s.index('type packWriter struct {')
 b=s.index('\nconst (',a)
 x=s[a:b]
 assert x.count('\tasync    bool')==1
 s=s[:a]+x.replace('\tasync    bool','\tasync    bool\n parallelWanted bool')+s[b:]
 a=s.index('func newPackWriter(')
 b=s.index('\nfunc (w *packWriter) firstErr',a)
 x=s[a:b]
 old='''\tw := &packWriter{f: f, body: sha256.New(), async: runtime.GOMAXPROCS(0) > 1 && !ingestAblate.syncWrite}
\tw.cur = packWBufPool.Get().(*packWBuf)
\tif !w.async {
\t\treturn w
\t}
\tw.free'''
 assert x.count(old)==1
 x=x.replace(old,'''\tw := &packWriter{f: f, body: sha256.New(), parallelWanted: runtime.GOMAXPROCS(0) > 1 && !ingestAblate.syncWrite}
\tw.cur = packWBufPool.Get().(*packWBuf)
\treturn w
}
func (w *packWriter) startAsync(){
  w.async=true
  w.free''')
 assert x.endswith('\treturn w\n}\n')
 x=x[:-len('\treturn w\n}\n')]+'}\n'
 s=s[:a]+x+s[b:]
 a=s.index('func (w *packWriter) submit()')
 b=s.index('\nfunc (w *packWriter) Write(',a)
 x=s[a:b]
 x=x.replace('\tb := w.cur','''\tb := w.cur
\tif w.parallelWanted && !w.async && (b.n==len(b.b) ||
        !ingestAblate.noEarlySync && w.written+int64(b.n)-w.syncMark>=packEarlySyncBytes) {w.startAsync()}''')
 x=x.replace('''\t\t\t\tw.setErr(err)
\t\t\t}
\t\t}
\t\tw.body''','''\t\t\t\tw.setErr(err)
\t\t\t}
\t\t\tw.written+=int64(b.n)
\t\t}
\t\tw.body''',1)
 s=s[:a]+x+s[b:]
if "header" in mode:
 a=s.index('// addEncoded appends')
 s=s[:a]+'''// writeRecordHeader avoids a temporary copy when the header fits in the
// current unpublished output span. The split path preserves every boundary.
func (w *packWriter) writeRecordHeader(e packEntry){
 b:=w.cur
 if len(b.b)-b.n>=packRecordHeaderSize{
  putPackRecordHeader(b.b[b.n:b.n+packRecordHeaderSize],e)
  b.n+=packRecordHeaderSize
  if b.n==len(b.b){w.submit()}
  return
 }
 var rec [packRecordHeaderSize]byte
 putPackRecordHeader(rec[:],e)
 w.Write(rec[:])
}

'''+s[a:]
 old='''\tvar rec [packRecordHeaderSize]byte
\tputPackRecordHeader(rec[:], e)
\tb.w.Write(rec[:])'''
 assert s.count(old)==1
 s=s.replace(old,'\tb.w.writeRecordHeader(e)')
Path(sys.argv[2]).write_text(s)
