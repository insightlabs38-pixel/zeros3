import pathlib,sys,difflib,subprocess,os
base=pathlib.Path(sys.argv[1]);d=pathlib.Path(sys.argv[2]);s=base.read_text();o=s
def one(a,b):
 global o
 assert o.count(a)==1,(a[:100],o.count(a));o=o.replace(a,b,1)
# Share existing derived facts lifecycle/checksum and two-generation budget.
a=o.index('func (l *factsLog) get(s *Store, k factsKey)');z=o.index('// add appends;',a)
new='''func (l *factsLog) get(s *Store,k factsKey)*colFacts{
    var f *colFacts
    l.getValidated(s,k,func(b []byte)bool{var ok bool;f,ok=decodeFacts(b);return ok})
    return f
}
func (l *factsLog) getValidated(s *Store,k factsKey,valid func([]byte)bool)[]byte{
    l.mu.Lock()
    defer l.mu.Unlock()
    l.open(s)
    for i:=range l.gen{
        x,ok:=l.gen[i].at[k];if !ok{continue}
        b:=make([]byte,x[1]+8)
        _,err:=l.gen[i].f.ReadAt(b,x[0])
        h:=sha256.New();h.Write(k[:]);h.Write(b[:x[1]])
        if err!=nil||!bytes.Equal(h.Sum(nil)[:8],b[x[1]:])||!valid(b[:x[1]]){delete(l.gen[i].at,k);continue}
        if i==1{l.add(s,k,b[:x[1]])}
        return b[:x[1]]
    }
    return nil
}
func (l *factsLog) put(s *Store,k factsKey,f *colFacts){l.putRaw(s,k,f.encode())}
func (l *factsLog) putRaw(s *Store,k factsKey,b []byte){
    l.mu.Lock()
    defer l.mu.Unlock()
    l.open(s)
    l.add(s,k,b)
}

'''
o=o[:a]+new+o[z:]
one('func runDataset(args []string) {',(d/'implementation.txt').read_text()+'''\nfunc runDataset(args []string) {
    if len(args)>0&&args[0]=="zarr-facts"{runDatasetZarrFacts(args[1:]);return}''')
one('       zeros3 dataset zarr [flags] CATALOG.json s3://BUCKET/PREFIX/','       zeros3 dataset zarr [flags] CATALOG.json s3://BUCKET/PREFIX/\n       zeros3 dataset zarr-facts -store DIR [-generation N] [-path ARRAY] TREE')
o=subprocess.run([os.environ.get('GOFMT','gofmt')],input=o,text=True,capture_output=True,check=True).stdout
(d/'native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),o.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
