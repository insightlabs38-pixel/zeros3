from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1])
subprocess.run([sys.executable,str(Path(__file__).resolve().parents[1]/'ma2370'/'generate.py'),str(p)],check=True)
s=p.read_text()
def sub(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
sub('func (s *Store) newPipeReader(sm *servedManifest, rng byteRange) *pipeReader {','''var ma2374Mode atomic.Uint32
var ma2374PipeStarts atomic.Uint64
var ma2374PartialTries atomic.Uint64

func (s *Store) newPipeReader(sm *servedManifest, rng byteRange) *pipeReader {
    ma2374PipeStarts.Add(1)''')
sub('pl.prefetchRemote(i)','pl.prefetchRemote(i, ma2374Mode.Load()==1)')
assert s.count('m.prefetchRemote(i)')==2
s=s.replace('m.prefetchRemote(i)','m.prefetchRemote(i,false)')
sub('func (m *manifestReader) prefetchRemote(i int) {','func (m *manifestReader) prefetchRemote(i int, wholeRecords bool) {')
a=s.index('func (m *manifestReader) prefetchRemote(');z=s.index('// span serves',a);q=s[a:z]
before='if lo > 0 || hi < length {'
assert q.count(before)==1
s=s[:a]+q.replace(before,'''if !wholeRecords && (lo > 0 || hi < length) {
                ma2374PartialTries.Add(1)''')+s[z:]
p.write_text(s)
