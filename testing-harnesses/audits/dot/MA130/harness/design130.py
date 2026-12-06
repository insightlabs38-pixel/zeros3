from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
mode=sys.argv[3].split('-')
if "view" in mode or "inline" in mode:
 a=s.index('\t\trun := make([]*remotePage',s.index('func (r *remoteStore) fill('))
 b=s.index('\n\t\t\tdone := 0',a)
 v='''\t\trun := pages[owned[lo]-first : owned[hi-1]-first+1]
\t\twg.Add(1)
\t\tgo func() {
\t\t\tdefer wg.Done()
\t\t\tdst := make([][]byte, len(run))
'''
 if "inline" in mode:
  v=v.replace('\t\t\tdst := make([][]byte, len(run))','''\t\t\tvar inline [8][]byte
\t\t\tvar dst [][]byte
\t\t\tif len(run) <= len(inline) {
\t\t\t\tdst = inline[:len(run)]
\t\t\t} else {
\t\t\t\tdst = make([][]byte,len(run))
\t\t\t}''')
 s=s[:a]+v+'''\t\t\tfor i,p := range run {
\t\t\t\tstart := p.k.idx * remotePageBytes
\t\t\t\tp.data = make([]byte, min(remotePageBytes, size-start))
\t\t\t\tdst[i] = p.data
\t\t\t}'''+s[b:]
if "retry" in mode:
 a=s.index('func (r *remoteStore) getInto(')
 b=s.index('\n// stream reads',a)
 x=s[a:b].replace('published := 0','published := 0\n\tvar retryScratch []byte')
 old='\t\t\t\tinto = make([]byte, len(d))'
 assert x.count(old)==1
 x=x.replace(old,'''\t\t\t\tif cap(retryScratch) < len(d) {
\t\t\t\t\tretryScratch = make([]byte, len(d))
\t\t\t\t}
\t\t\t\tinto = retryScratch[:len(d)]''')
 s=s[:a]+x+s[b:]
if "tail" in mode:
 a=s.index('func (r *remoteStore) getInto(')
 b=s.index('\n// stream reads',a)
 x=s[a:b]
 old='\t\tif extra, _ := io.Copy(io.Discard, io.LimitReader(resp.Body, 1)); extra != 0 {'
 assert x.count(old)==1
 x=x.replace(old,'\t\tvar extra [1]byte\n\t\tif n, _ := io.ReadFull(resp.Body, extra[:]); n != 0 {')
 s=s[:a]+x+s[b:]
Path(sys.argv[2]).write_text(s)
