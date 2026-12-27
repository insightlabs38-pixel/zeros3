from pathlib import Path
import sys
p=Path(sys.argv[1]).read_text();d=Path(sys.argv[2])
a=p.index('// ---- a backup that follows a bucket')
b=p.index('// s3Get reads',a)
q=p[a:b]
def sub(x,y):
 global q
 assert q.count(x)==1,(x,q.count(x))
 q=q.replace(x,y)
sub('''\treport ChangesMirrorReport
}''','''    report ChangesMirrorReport
    checkpointMode string // auto, snapshot, journal
    checkpoint *mirrorMetaPointer
    dirty map[string]bool
    savedMeta []byte
    lock *os.File
}''')
sub('''\tif err := json.Unmarshal(b, &m.st); err != nil || m.st.Format != changesMirrorFormat {
\t\treturn cmp.Or(err, errors.New("changes mirror: not a mirror's state"))
\t}''','''    var head struct{Format string `json:"format"`}
    if err:=json.Unmarshal(b,&head);err!=nil{return err}
    if head.Format==mirrorMetaFormat {
        if err:=m.loadMeta(b);err!=nil{return err}
    } else if err:=json.Unmarshal(b,&m.st);err!=nil||m.st.Format!=changesMirrorFormat {
        return cmp.Or(err,errors.New("changes mirror: not a mirror's state"))
    }''')
sub('''\treturn nil
}

func (m *changesMirror) save() error {
\tb, err := json.Marshal(&m.st)
\tif err != nil {
\t\treturn err
\t}
\treturn saveFileSynced(m.statePath(), b)
}''','''    m.savedMeta,err=m.metaBytes()
    return err
}

const mirrorMetaFormat="zeros3-changes-mirror-metadata-v1"
const mirrorMetaThreshold=128<<10

type mirrorMetaPointer struct {
    Format string `json:"format"`
    Base string `json:"base"`
    Head string `json:"head"`
    Steps int `json:"steps"`
    BaseBytes int64 `json:"base_bytes"`
    DeltaBytes int64 `json:"delta_bytes"`
}
type mirrorMetaRecord struct {
    Kind string `json:"kind"`
    Parent string `json:"parent,omitempty"`
    Origin string `json:"origin,omitempty"`
    State ChangesMirror `json:"state"`
    Put map[string]ChangesMirrorEntry `json:"put,omitempty"`
    Del []string `json:"del,omitempty"`
}

func (m *changesMirror) lockDir() error {
    if err:=os.MkdirAll(m.dir,0755);err!=nil{return err}
    f,err:=os.OpenFile(filepath.Join(m.dir,".mirror.lock"),os.O_CREATE|os.O_RDWR,0600)
    if err!=nil{return err}
    if err=syscall.Flock(int(f.Fd()),syscall.LOCK_EX|syscall.LOCK_NB);err!=nil{f.Close();return fmt.Errorf("changes mirror: directory already in use: %w",err)}
    m.lock=f
    return nil
}
func (m *changesMirror) unlockDir(){if m.lock!=nil{m.lock.Close();m.lock=nil}}
func (m *changesMirror) metaDir()string{return filepath.Join(m.dir,"mirror-meta")}
func (m *changesMirror) metaBytes()([]byte,error){st:=m.st;st.Objects=nil;return json.Marshal(st)}
func (m *changesMirror) changed(k string){if m.dirty==nil{m.dirty=map[string]bool{}};m.dirty[k]=true}

func decodeMirrorMeta(b []byte,v any)error{
    d:=json.NewDecoder(bytes.NewReader(b));d.DisallowUnknownFields()
    if err:=d.Decode(v);err!=nil{return err}
    var extra any
    if err:=d.Decode(&extra);err!=io.EOF{return errors.New("changes mirror: extra metadata document")}
    return nil
}
func (m *changesMirror) readMeta(sum string)(r mirrorMetaRecord,n int64,err error){
    if !isLowerHex(sum,64){return r,0,errors.New("changes mirror: invalid metadata digest")}
    b,e:=os.ReadFile(filepath.Join(m.metaDir(),sum));if e!=nil{return r,0,e}
    if fmt.Sprintf("%x",sha256.Sum256(b))!=sum{return r,0,errors.New("changes mirror: damaged metadata record")}
    e=decodeMirrorMeta(b,&r)
    return r,int64(len(b)),e
}
func (m *changesMirror) loadMeta(b []byte)error{
    var p mirrorMetaPointer
    if err:=decodeMirrorMeta(b,&p);err!=nil{return err}
    if p.Format!=mirrorMetaFormat||p.Steps<0||p.BaseBytes<=0||p.DeltaBytes<0||!isLowerHex(p.Base,64)||!isLowerHex(p.Head,64){return errors.New("changes mirror: invalid checkpoint")}
    var rows []mirrorMetaRecord
    at:=p.Head
    seen:=map[string]bool{}
    var total int64
    for len(rows)<p.Steps {
        if at==p.Base||seen[at]{return errors.New("changes mirror: short or cyclic metadata chain")}
        seen[at]=true
        r,n,e:=m.readMeta(at);if e!=nil{return e}
        if r.Kind!="delta"||r.Origin!=p.Base||r.State.Format!=changesMirrorFormat||r.State.Objects!=nil||!isLowerHex(r.Parent,64)||n>p.DeltaBytes-total{return errors.New("changes mirror: invalid metadata delta")}
        rows=append(rows,r);total+=n;at=r.Parent
    }
    if at!=p.Base||total!=p.DeltaBytes{return errors.New("changes mirror: incomplete metadata chain")}
    base,n,e:=m.readMeta(at);if e!=nil{return e}
    if base.Kind!="base"||base.State.Format!=changesMirrorFormat||base.State.Objects==nil||base.Parent!=""||base.Origin!=""||len(base.Put)+len(base.Del)!=0||n!=p.BaseBytes{return errors.New("changes mirror: invalid metadata base")}
    st:=base.State
    for i:=len(rows)-1;i>=0;i--{
        r:=rows[i];if r.State.Bucket!=st.Bucket||r.State.Prefix!=st.Prefix{return errors.New("changes mirror: metadata scope changed")}
        obj:=st.Objects
        for _,k:=range r.Del{if _,ok:=r.Put[k];ok{return errors.New("changes mirror: contradictory metadata delta")};delete(obj,k)}
        for k,v:=range r.Put{obj[k]=v}
        st=r.State;st.Objects=obj
    }
    m.st,m.checkpoint=st,&p
    return nil
}
func (m *changesMirror) writeMeta(b []byte)(string,error){
    if err:=os.MkdirAll(m.metaDir(),0700);err!=nil{return "",err}
    if m.checkpoint==nil{if err:=syncDir(m.dir);err!=nil{return "",err}}
    sum:=fmt.Sprintf("%x",sha256.Sum256(b));name:=filepath.Join(m.metaDir(),sum)
    if old,e:=os.ReadFile(name);e==nil{
        if !bytes.Equal(old,b){return "",errors.New("changes mirror: metadata identity differs")}
        // If a prior process left a staged complete record, make its directory durable.
        return sum,syncDir(m.metaDir())
    }else if !errors.Is(e,os.ErrNotExist){return "",e}
    return sum,saveFileSynced(name,b)
}
func (m *changesMirror) reclaimMeta(keep string){
    // Only the CLI's exclusive writer may reclaim after successful pointer replacement.
    if m.lock==nil{return}
    ents,e:=os.ReadDir(m.metaDir());if errors.Is(e,os.ErrNotExist){return}
    if e==nil{
        for _,x:=range ents{
            n:=x.Name();if n!=keep&&isLowerHex(n,64)&&!x.IsDir(){if e=os.Remove(filepath.Join(m.metaDir(),n));e!=nil{break}}
        }
    }
    if e==nil{e=syncDir(m.metaDir())}
    if e!=nil{fmt.Fprintf(os.Stderr,"changes mirror: metadata cleanup: %v\\n",e)}
}
func (m *changesMirror) save() error {
    meta,err:=m.metaBytes();if err!=nil{return err}
    if m.checkpoint==nil || m.checkpointMode=="snapshot" {
        b,err:=json.Marshal(&m.st);if err!=nil{return err}
        if m.checkpointMode=="snapshot" || m.checkpointMode!="journal" && len(b)<mirrorMetaThreshold {
            if err=saveFileSynced(m.statePath(),b);err!=nil{return err}
            had:=m.checkpoint!=nil;m.checkpoint=nil;m.savedMeta=meta;m.dirty=nil
            if had{m.reclaimMeta("")}
            return nil
        }
    }
    if m.checkpoint!=nil && len(m.dirty)==0 && bytes.Equal(meta,m.savedMeta){return nil}
    p:=mirrorMetaPointer{Format:mirrorMetaFormat}
    compact:=m.checkpoint==nil
    var body []byte
    if !compact {
        p=*m.checkpoint
        st:=m.st;st.Objects=nil
        r:=mirrorMetaRecord{Kind:"delta",Parent:p.Head,Origin:p.Base,State:st,Put:map[string]ChangesMirrorEntry{}}
        for k:=range m.dirty{if v,ok:=m.st.Objects[k];ok{r.Put[k]=v}else{r.Del=append(r.Del,k)}}
        slices.Sort(r.Del)
        body,err=json.Marshal(r);if err!=nil{return err}
        compact=p.Steps>=128 || int64(len(body))>=p.BaseBytes/2-p.DeltaBytes
    }
    if compact{
        body,err=json.Marshal(mirrorMetaRecord{Kind:"base",State:m.st});if err!=nil{return err}
    }
    sum,err:=m.writeMeta(body);if err!=nil{return err}
    if compact {p=mirrorMetaPointer{Format:mirrorMetaFormat,Base:sum,Head:sum,BaseBytes:int64(len(body))}} else {p.Head=sum;p.Steps++;p.DeltaBytes+=int64(len(body))}
    b,err:=json.Marshal(p);if err!=nil{return err}
    if err=saveFileSynced(m.statePath(),b);err!=nil{return err}
    m.checkpoint=&p;m.savedMeta=meta;m.dirty=nil
    if compact{m.reclaimMeta(p.Base)}
    return nil
}''')
sub('''\t\t\t\tdelete(m.st.Objects, k)
\t\t\t\tm.report.Removed++''','''                delete(m.st.Objects,k)
                m.changed(k)
                m.report.Removed++''')
sub('''\t\t\tdelete(m.st.Objects, k) // a later change of the key settles it
\t\t\tpending[k] = true''','''            if _,ok:=m.st.Objects[k];ok{m.changed(k)}
            delete(m.st.Objects,k) // a later change of the key settles it
            pending[k]=true''')
sub('''\t\tm.st.Objects[k] = e
\t}''','''        m.st.Objects[k] = e
        m.changed(k)
    }''')
p=p[:a]+q+p[b:]
# Native CLI exclusive writer and explicit old-format compatibility.
a=p.index('func runChanges(');b=p.index('\nfunc ',a+12)
q=p[a:b]
sub('''\tdir := f.String("dir", "", "mirror: the backup's directory (state in mirror.json, contents in blobs/ by SHA-256)")''','''    dir:=f.String("dir","","mirror: backup directory (mirror.json checkpoint, blobs/ by SHA-256)")
    checkpoint:=f.String("checkpoint-mode","auto","mirror metadata: auto selects incremental checkpoints for larger state; snapshot writes the old full JSON; journal forces incremental metadata")''')
sub('''\t\tm := &changesMirror{dir: *dir, src: src, get: changesS3Get(cfg)}
\t\tif err := m.load''','''        if *checkpoint!="auto"&&*checkpoint!="snapshot"&&*checkpoint!="journal"{fail(errors.New("mirror checkpoint mode: auto, snapshot or journal"))}
        m:=&changesMirror{dir:*dir,src:src,get:changesS3Get(cfg),checkpointMode:*checkpoint}
        if err:=m.lockDir();err!=nil{fail(err)}
        defer m.unlockDir()
        if err := m.load''')
p=p[:a]+q+p[b:]
(d/'candidate.go').write_text(p)
