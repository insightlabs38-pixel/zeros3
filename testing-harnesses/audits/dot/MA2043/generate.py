from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
start=s.index('func remoteStoreFor(');end=s.index('func (r *remoteStore) close()',start)
v=s[start:end]
a='''	if v, ok := remoteStores.Load(root); ok {
		return v.(*remoteStore), nil
	}'''
assert v.count(a)==1
v=v.replace(a,a+'''
 if ma2043InitEnabled.Load(){
  l:=ma2043Stripe(root);l.Lock();defer l.Unlock()
  if v,ok:=remoteStores.Load(root);ok{return v.(*remoteStore),nil}
 }''',1)
a='''	if v, ok := remoteStores.LoadAndDelete(filepath.Clean(root)); ok {
		v.(*remoteStore).close()
	}'''
b='''root=filepath.Clean(root)
 if ma2043InitEnabled.Load(){l:=ma2043Stripe(root);l.Lock();defer l.Unlock()}
 if v,ok:=remoteStores.LoadAndDelete(root);ok{v.(*remoteStore).close()}'''
assert v.count(a)==1
v=v.replace(a,b,1)
before="""var ma2043InitEnabled atomic.Bool
var ma2043Opened atomic.Int64
var ma2043InitLocks [64]sync.Mutex
func ma2043Stripe(root string)*sync.Mutex{
 h:=uint64(14695981039346656037)
 for i:=0;i<len(root);i++{h=(h^uint64(root[i]))*1099511628211}
 return &ma2043InitLocks[h%uint64(len(ma2043InitLocks))]
}
"""
s=s[:start]+before+v+s[end:]
a='func openRemoteDiskCache(dir string, limit int64, stats *remoteStats) *remoteDiskCache {'
assert s.count(a)==1
p.write_text(s.replace(a,a+'\n ma2043Opened.Add(1)',1))
t=Path('ma2042/src/ma2042_test.go').read_text().replace('ma2042','ma2043').replace('MA2042','MA2043').replace('ConcurrentFirstSignedCacheOpen','CoalesceConcurrentFirstSignedCacheOpen')
t=t.replace('for _, prior := range []int{0, 1024}', 'for _, prior := range []int{1024}')
t=t.replace('for rep := range 2 {\n\t\t\t\tremoteDiskCacheBytes = 0','for rep := range 3 {\n for step:=range 2 {\n gate:=(rep+step)%2==1\n ma2043InitEnabled.Store(gate)\n remoteDiskCacheBytes = 0')
t=t.replace('cache-open-%d-%d-r%d", prior, readers, rep','cache-open-%d-%d-r%d-%t", prior, readers, rep,gate')
t=t.replace('opened_before_http=%d opened_first_http=', 'gate=%t opened_before_http=%d opened_first_http=').replace('prior, readers, rep, preHTTP-first','prior, readers, rep,gate, preHTTP-first')
t=t.replace('final := ma2043Opened.Load()','final := ma2043Opened.Load()\n if gate&&final-first!=1{t.Fatalf("gate opened %d disk caches",final-first)}')
t=t.rstrip()
assert t.endswith('}')
t=t[:-1]+'}\n}\n'
Path('ma2043/ma2043_test.go').write_text(t)
