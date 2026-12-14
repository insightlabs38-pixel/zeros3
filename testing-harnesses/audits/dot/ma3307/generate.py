from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index("func (s *Store) buildSnapshotPages(")
j=s.index("// snapshotPageWriters",i)
c=s[i:j]
q='''\tb := newMetadataTree(key, func(sum [32]byte, body []byte) error {'''
assert c.count(q)==1
c=c.replace(q,'''    type task struct {sum [32]byte; body []byte}
    var jobs chan task
    var workers sync.WaitGroup
    write:=func(t task){
        defer wg.Done()
        err:=s.putSnapshotPage(dir,t.sum,t.body)
        <-slots
        if err!=nil{
            mu.Lock()
            if werr==nil{werr=err}
            mu.Unlock()
        }
    }
    if ma3307Workers.Load(){
        jobs=make(chan task)
        for range snapshotPageWriters{
            workers.Add(1)
            go func(){defer workers.Done();for t:=range jobs{write(t)}}()
        }
    }
    b := newMetadataTree(key,func(sum [32]byte,body []byte)error{''')
q='''\t\tgo func() {
\t\t\tdefer wg.Done()
\t\t\terr := s.putSnapshotPage(dir, sum, body)
\t\t\t<-slots
\t\t\tif err != nil {
\t\t\t\tmu.Lock()
\t\t\t\tif werr == nil {
\t\t\t\t\twerr = err
\t\t\t\t}
\t\t\t\tmu.Unlock()
\t\t\t}
\t\t}()'''
assert c.count(q)==1
c=c.replace(q,'''        t:=task{sum,body}
        if jobs!=nil{jobs<-t}else{go write(t)}''')
assert c.count("\twg.Wait()")==1
c=c.replace("\twg.Wait()","if jobs!=nil{close(jobs);workers.Wait()}\n    wg.Wait()")
s=s[:i]+c+s[j:]
i=s.index("func (s *Store) putSnapshotPage(")
j=s.index("\nfunc ",i+1)
c=s[i:j]
q="prior, err := readBoundedFile(path, metaPageLimit)"
assert c.count(q)==1
c=c.replace(q,'''var same bool
    var err error
    if ma3307Reuse.Load(){
        same,err=ma3307CompareBounded(path,body,metaPageLimit)
    }else{
        var prior []byte
        prior,err=readBoundedFile(path,metaPageLimit)
        same=bytes.Equal(prior,body)
    }''')
assert c.count("if !bytes.Equal(prior, body)") == 1
c=c.replace("if !bytes.Equal(prior, body)","if !same")
s=s[:i]+c+s[j:]
s+='''
var ma3307Reuse,ma3307Workers atomic.Bool
func ma3307CompareBounded(path string,expected []byte,limit int64)(bool,error){
    f,e:=os.Open(path)
    if e!=nil{return false,e}
    defer f.Close()
    p:=getClassBuf(metaPageTarget)
    defer putClassBuf(p)
    at:=0
    same:=true
    for left:=limit+1;left>0;{
        n,e:=f.Read((*p)[:min(int64(len(*p)),left)])
        if at+n>len(expected) || !bytes.Equal((*p)[:n],expected[at:min(at+n,len(expected))]){
            same=false
        }
        at+=n
        left-=int64(n)
        if e==io.EOF{break}
        if e!=nil{return false,e}
    }
    return same&&at==len(expected),nil
}
'''
b.write_text(s)
