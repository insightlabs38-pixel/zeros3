#!/usr/bin/env python3
"""Bound independent slow page writes without moving publication fences."""
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
i=s.index('func (s *Store) buildSnapshotPages178(')
j=s.index('func (s *Store) decodeStoredSnapshot(',i)
f=s[i:j]
assert f.count('var compare bytes.Buffer')==1
f=f.replace('var compare bytes.Buffer','var compare bytes.Buffer\n pending:=snapshotPageWriter179{tmp:filepath.Join(s.root,"tmp"),write:writeFileDurable}',1)
a='return writeFileDurable(filepath.Join(s.root, "tmp"), path, body)'
assert f.count(a)==1
f=f.replace(a,'return pending.add(path,body)',1)
f=f.replace('''if err := b.add([]byte(e.Key), &row); err != nil {
			return nil, err
		}''','''if err := b.add([]byte(e.Key), &row); err != nil {
            return nil, pending.preferEarlier(err)
        }''')
a='''return nil, fmt.Errorf("%w: invalid page entry %q", errSnapshotCorrupt, e.Key)'''
assert f.count(a)==1
f=f.replace(a,'return nil, pending.preferEarlier(fmt.Errorf("%w: invalid page entry %q",errSnapshotCorrupt,e.Key))',1)
a='''root, err := b.finish()
	if err != nil {
		return nil, err
	}
	if err := syncDir(dir);'''
assert f.count(a)==1
f=f.replace(a,'''root, err := b.finish()
 if err!=nil{return nil,pending.preferEarlier(err)}
 if err=pending.flush();err!=nil{return nil,err}
 if err := syncDir(dir);''',1)
lib='''
// Each page remains a durable temp-write, individual fsync and rename. Batches
// contain only independent new pages with owned encoded buffers. All work joins
// before the existing directory sync; the snapshot is still published last.
const snapshotPageBatch179=4
var snapshotPageCredits179=make(chan struct{},2)

type snapshotPageJob179 struct{path string; body []byte}
type snapshotPageWriter179 struct{
 tmp string
 write func(string,string,[]byte)error
 n,probes,slow int
 parallel bool
 jobs [snapshotPageBatch179]snapshotPageJob179
}
func(w *snapshotPageWriter179)add(path string,body []byte)error{
 if !w.parallel{
  if w.probes>=3{return w.write(w.tmp,path,body)}
  started:=time.Now()
  e:=w.write(w.tmp,path,body)
  if time.Since(started)>=250*time.Microsecond{w.slow++}
  w.probes++
  w.parallel=w.probes==3 && w.slow==3
  return e
 }
 w.jobs[w.n]=snapshotPageJob179{path,body}
 w.n++
 if w.n==len(w.jobs){return w.flush()}
 return nil
}
func(w *snapshotPageWriter179)flush()error{
 n:=w.n
 if n==0{return nil}
 w.n=0
 defer clear(w.jobs[:n])
 serial:=func()error{
  for _,job:=range w.jobs[:n]{
   if err:=w.write(w.tmp,job.path,job.body);err!=nil{return err}
  }
  return nil
 }
 if n==1{return serial()}
 select{
 case snapshotPageCredits179<-struct{}{}:
  defer func(){<-snapshotPageCredits179}()
 default:
  return serial()
 }
 var group sync.WaitGroup
 var errors [snapshotPageBatch179]error
 for i,job:=range w.jobs[:n]{group.Go(func(){errors[i]=w.write(w.tmp,job.path,job.body)})}
 group.Wait()
 for _,err:=range errors[:n]{if err!=nil{return err}}
 return nil
}
func(w *snapshotPageWriter179)preferEarlier(later error)error{
 if err:=w.flush();err!=nil{return err}
 return later
}

'''
sys.stdout.write(s[:i]+lib+f+s[j:])
