from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (b *remoteBody) readIndex(');z=s.index('// spanReadable reports',a);q=s[a:z]
before='func (b *remoteBody) readIndex(path string) *remoteReadIndex {'
after='''var ma2369ParseCalls atomic.Uint64
func (b *remoteBody) readIndex(path string) *remoteReadIndex {
    return b.ma2369ReadIndex(path,true)
}

func (b *remoteBody) ma2369ReadIndex(path string, admit bool) *remoteReadIndex {'''
assert q.count(before)==1;q=q.replace(before,after)
before='''	c.Lock()
	defer c.Unlock()
	if old := c.m[k]; old != nil {'''
after='''    ma2369ParseCalls.Add(1)
    if !admit {return ri}
	c.Lock()
	defer c.Unlock()
	if old := c.m[k]; old != nil {'''
assert q.count(before)==1
p.write_text(s[:a]+q.replace(before,after)+s[z:])
