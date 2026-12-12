from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
needle='type remoteStore struct {'
assert s.count(needle)==1
s=s.replace(needle,'''var lr711SuppressSpeculative atomic.Bool
var lr711AlreadyDecoded, lr711RepeatPromoted, lr711Spans atomic.Int64

type remoteStore struct {
 lr711Demand,lr711Background atomic.Int64''')
a=s.index('func (r *remoteStore) getInto(');b=s.index('func (r *remoteStore) head(',a)
q=s[a:b]
needle='r.stats.Gets.Add(1)'
assert q.count(needle)==2
q=q.replace(needle,needle+'''
  if ctx.Value(remoteBackgroundKey{})!=nil{r.lr711Background.Add(1)}else{r.lr711Demand.Add(1)}''')
s=s[:a]+q+s[b:]
a=s.index('func (r *remoteStore) prefetch(');b=s.index('\n// ---- persistent page cache',a);q=s[a:b]
needle='if remoteCacheBytes <= 0 || len(ranges) == 0 {'
assert q.count(needle)==1
q=q.replace(needle,'if lr711SuppressSpeculative.Load() || remoteCacheBytes <= 0 || len(ranges) == 0 {')
s=s[:a]+q+s[b:]
a=s.index('func (m *manifestReader) span(');b=s.index('\n// primary is the packed record',a);q=s[a:b]
needle='''if _, ok := m.cc.get(&sum); ok || m.admit && m.cc.repeat(&sum) {
		return nil, false // cached, or read recently: the whole read lets the cache admit it
	}'''
assert q.count(needle)==1
q=q.replace(needle,'''if _,ok:=m.cc.get(&sum);ok{
  lr711AlreadyDecoded.Add(1)
  return nil,false
 }
 if m.admit && m.cc.repeat(&sum){
  lr711RepeatPromoted.Add(1)
  return nil,false
 }''')
q=q.replace('return data[lo-at : hi-at], true','lr711Spans.Add(1)\n return data[lo-at : hi-at], true')
p.write_text(s[:a]+q+s[b:])
