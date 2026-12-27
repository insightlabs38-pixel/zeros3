from pathlib import Path
import sys
p=Path(sys.argv[1]).read_text();d=Path(sys.argv[2])
a=p.index('// ---- a backup that follows a bucket');b=p.index('// s3Get reads',a)
q=p[a:b]
def sub(x,y):
 global q
 assert q.count(x)==1,(x,q.count(x))
 q=q.replace(x,y)
sub('''\treport ChangesMirrorReport
}''','''    report ChangesMirrorReport
    readOnly bool // checker must never create a new empty mirror
}''')
sub('''\tif errors.Is(err, os.ErrNotExist) {
\t\tm.st = ChangesMirror''','''    if errors.Is(err,os.ErrNotExist) {
        if m.readOnly{return err}
        m.st = ChangesMirror''')
q+='''// ChangesMirrorCheck reports only the current checkpoint and its local bodies.
type ChangesMirrorCheck struct{
    Objects int `json:"objects"`
    Unique int `json:"unique_bodies"`
    Verified int `json:"verified_bodies"`
    Bytes int64 `json:"verified_bytes"`
    Pending int `json:"pending_keys"`
    Complete bool `json:"complete"`
    Problems []string `json:"problems,omitempty"`
}

func (m *changesMirror) check(ctx context.Context)(v ChangesMirrorCheck,err error){
    v.Objects=len(m.st.Objects);v.Pending=len(m.st.Pending)
    want:=map[string]int64{}
    for _,k:=range slices.Sorted(maps.Keys(m.st.Objects)){
        e:=m.st.Objects[k]
        if !isLowerHex(e.SHA256,64)||e.Size<0{v.Problems=append(v.Problems,fmt.Sprintf("%q: invalid body identity",k));continue}
        if old,ok:=want[e.SHA256];ok&&old!=e.Size{
            v.Problems=append(v.Problems,fmt.Sprintf("%q: conflicting body size",k));continue
        }
        want[e.SHA256]=e.Size
    }
    v.Unique=len(want)
    buf:=make([]byte,128<<10)
    for _,sum:=range slices.Sorted(maps.Keys(want)){
        if err=ctx.Err();err!=nil{return v,err}
        name:=filepath.Join(m.dir,"blobs",sum)
        info,e:=os.Lstat(name)
        if e!=nil||!info.Mode().IsRegular()||info.Size()!=want[sum]{
            v.Problems=append(v.Problems,fmt.Sprintf("%s: missing or wrong-sized body",sum));continue
        }
        f,e:=os.Open(name)
        if e!=nil{v.Problems=append(v.Problems,fmt.Sprintf("%s: %v",sum,e));continue}
        actual,e:=f.Stat()
        if e!=nil||!actual.Mode().IsRegular()||actual.Size()!=want[sum]{
            f.Close();v.Problems=append(v.Problems,fmt.Sprintf("%s: changed body size/type",sum));continue
        }
        h:=sha256.New();left:=want[sum]
        for left>0 {
            if e=ctx.Err();e!=nil{f.Close();return v,e}
            n,re:=io.ReadFull(f,buf[:min(int64(len(buf)),left)])
            if n>0{h.Write(buf[:n]);left-=int64(n)}
            if re!=nil{e=re;break}
        }
        if e==nil {var extra [1]byte;n,re:=f.Read(extra[:]);if n!=0||re!=io.EOF{e=errRepLimit}}
        e=cmp.Or(e,f.Close())
        if e!=nil||left!=0||hex.EncodeToString(h.Sum(nil))!=sum{
            v.Problems=append(v.Problems,fmt.Sprintf("%s: body does not match checkpoint",sum));continue
        }
        v.Verified++;v.Bytes+=want[sum]
    }
    if v.Pending>0{v.Problems=append(v.Problems,fmt.Sprintf("%d keys are pending",v.Pending))}
    v.Complete=len(v.Problems)==0&&v.Verified==v.Unique
    return v,nil
}

'''
p=p[:a]+q+p[b:]
a=p.index('func runChanges(');b=p.index('\nfunc ',a+12);q=p[a:b]
sub('[]string{"read", "status", "snapshot", "mirror"}','[]string{"read", "status", "snapshot", "mirror", "mirror-check"}')
sub('changes [read|status|snapshot|mirror]','changes [read|status|snapshot|mirror|mirror-check]')
sub('''\tif *root != "" {
\t\tif *ownerName != "" || sub == "mirror" {''','''    if *root != "" {
        if *ownerName != "" || sub == "mirror" || sub=="mirror-check" {''')
sub('''\tcase "mirror":
\t\tif *dir == "" || *bucket == "" {''','''    case "mirror-check":
        if *dir==""||*bucket==""{fail(errors.New("mirror-check needs -dir and -bucket"))}
        m:=&changesMirror{dir:*dir,readOnly:true}
        if err:=m.load(*bucket,*prefix);err!=nil{fail(err)}
        v,err:=m.check(ctx);volPrint(v)
        if err!=nil{fail(err)}
        if !v.Complete{fail(errors.New("mirror checkpoint or bodies are incomplete"))}
    case "mirror":
        if *dir == "" || *bucket == "" {''')
p=p[:a]+q+p[b:]
(d/'candidate.go').write_text(p)
