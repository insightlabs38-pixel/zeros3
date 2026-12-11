from pathlib import Path
p=Path(__file__).resolve().parent/'src'/'zeros3.go'
s=p.read_text()
a=s.index('func (r *remoteStore) fill(')
b=s.index('// readAt reads',a)
t=s[a:b]
assert '\tvar wg sync.WaitGroup' in t
t=t.replace('\tvar wg sync.WaitGroup','\tvar wg *sync.WaitGroup')
lo=t.index('\t\twg.Add(1)')
hi=t.index('\t\tlo = hi',lo)
orig=t[lo:hi]
j=orig.index('\t\t\tdone :=')
k=orig.index('\n\t\t}()',j)
run='\n'.join(row.removeprefix('\t\t') for row in orig[j:k].splitlines())
replacement='''		if ma1555Inline && lo == 0 && hi == len(owned) {
			r.ma1555FillRun(key,size,name,run,dst)
			return
		}
		if wg == nil {
			wg = &sync.WaitGroup{}
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			r.ma1555FillRun(key,size,name,run,dst)
		}()
'''
t=t[:lo]+replacement+t[hi:]
t=t.replace('\twg.Wait()','\tif wg != nil { wg.Wait() }')
t+='''func (r *remoteStore) ma1555FillRun(key string, size int64, name string, run []*remotePage, dst [][]byte) {
'''+run+'\n}\n\n'
p.write_text(s[:a]+'var ma1555Inline bool\n\n'+t+s[b:])
