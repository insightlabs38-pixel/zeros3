from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('// readRemoteSpan is readPackedSpan');z=s.index('// remotePlan collects',a);q=s[a:z]
before='func (st *packState) readRemoteSpan(sum [32]byte, loc packLoc, b *remoteBody, off, n int64, tr *packTrace) ([]byte, int64, error) {'
after='''var ma2376Mode atomic.Uint32
var ma2376Borrows atomic.Uint64

func (st *packState) readRemoteSpan(sum [32]byte, loc packLoc, b *remoteBody, off, n int64, tr *packTrace, fds *packFDCache) ([]byte, int64, error) {'''
assert q.count(before)==1
q=q.replace(before,after)
before='''f, err := openPack(path)
	if err != nil {
		return nil, 0, err
	}
	defer f.Close()'''
after='''var f *packFile
    if ma2376Mode.Load()==1 && fds!=nil{
        d,e:=fds.get(path)
        if e==nil {
            if d.f.body==b{
                f=d.f
                ma2376Borrows.Add(1)
                defer fds.put(d)
            }else{
                fds.put(d)
            }
        }
    }
    if f==nil{
        var err error
        f,err=openPack(path)
        if err!=nil{return nil,0,err}
        defer f.Close()
    }'''
assert q.count(before)==1
s=s[:a]+q.replace(before,after)+s[z:]
before='return st.readRemoteSpan(sum, loc, b, off, n, tr)'
assert s.count(before)==1
p.write_text(s.replace(before,'return st.readRemoteSpan(sum, loc, b, off, n, tr, fds)'))
