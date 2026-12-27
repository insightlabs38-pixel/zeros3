from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i=s.index('func (s *Store) scopeNow(');j=s.index('\n}\n',i)+2
f=s[i:j]
marker='''	for hist.next() && bytes.HasPrefix(hist.key, []byte(lo)) {'''
k=f.index(marker)
prefix=f[:k]+'''    return s.scopeReadViews(x, objs,hist,list,uploads)
}'''
tail=f[k:]
tail=tail.replace('if x.d.Entries, err = s.snapshotEntriesOf(objs, bucket, list); err != nil {\n\t\treturn nil, err\n\t}', '''entries,err:=s.snapshotEntriesOf(objs,bucket,list)
    if err!=nil{return nil,err}
    x.d.Entries=entries''',1)
assert 'x.d.Entries=entries' in tail
helper='''
// scopeReadViews materializes immutable namespace views captured by the caller.
func (s *Store) scopeReadViews(x *scopeState, objs *nsView[*objectEntry], hist *nsView[[]*historyVersionEntry], list string, uploads int) (*scopeState,error) {
    bucket:=x.bucket
    lo:=nsKey(bucket,list)
'''+tail
s=s[:i]+prefix+'\n'+helper+s[j:]
i=s.index('func (s *Store) recoveryState()');j=s.index('\n}\n',i)+2;f=s[i:j]
a=f.index('\tp := &RecoveryPlan')
b=f.index('\n\tsnaps, err :=',a)
orig=f[a:b]
replacement='''    p := &RecoveryPlan{Format:recoveryFormat, Version:recoveryVersion, Store:s.formatSnapshot().StoreID}
    cut,err:=s.captureRecoveryNamespace()
    if err!=nil{return nil,err}
    p.JournalSeq,p.Taken=cut.seq,cut.taken
    p.Roots,err=s.recoveryNamespaceRoots(cut)
    cut.close()
    if err!=nil{return nil,err}
    p.Settings.Buckets=cut.buckets
    set:=&p.Settings
'''
f=f[:a]+replacement+f[b:]
helper='''
// recoveryNamespaceCut pins one committed namespace view; independently
// published typed roots and server configuration have other boundaries.
type recoveryNamespaceCut struct {
    seq uint64
    taken time.Time
    buckets []RecoveryBucket
    uploads map[string]int
    objs *nsView[*objectEntry]
    hist *nsView[[]*historyVersionEntry]
    release []func()
}
func (c *recoveryNamespaceCut) close(){for _,f:=range c.release{f()};c.release=nil}

func (s *Store) captureRecoveryNamespace() (*recoveryNamespaceCut,error) {
    s.commitMu.Lock()
    defer s.commitMu.Unlock()
    s.mu.Lock()
    defer s.mu.Unlock()
    c:=&recoveryNamespaceCut{seq:s.journal.nextSeq-1,taken:time.Now().UTC()}
    for _,b:=range s.buckets{
        c.buckets=append(c.buckets,RecoveryBucket{Name:b.name,Created:b.createdAt.UTC(),Versioning:b.versions,Lifecycle:b.lifecycle.record()})
    }
    if len(c.buckets)==0{return c,nil}
    c.uploads=map[string]int{}
    for _,u:=range s.uploads{c.uploads[u.bucket]++}
    objs,release,err:=s.nsObjectView("")
    if err!=nil{return nil,err}
    c.objs=objs;c.release=append(c.release,release)
    hist,release,err:=s.nsHistoryView("")
    if err!=nil{c.close();return nil,err}
    c.hist=hist;c.release=append(c.release,release)
    return c,nil
}

// Materialize and hash one bucket at a time outside the publication locks.
// Reposition the two captured views, not current mutable namespace tables.
func (s *Store) recoveryNamespaceRoots(c *recoveryNamespaceCut)(out []RecoveryRoot,err error){
    slices.SortFunc(c.buckets,func(a,b RecoveryBucket)int{return strings.Compare(a.Name,b.Name)})
    for i:=range c.buckets{
        b:=&c.buckets[i]
        b.Follows=s.followOf(b.Name)!=nil // server declaration, not a namespace field
        lo:=nsKey(b.Name,"")
        c.objs.seek(lo);c.hist.seek(lo)
        at,rule:=b.Created,b.Lifecycle
        x:=&scopeState{bucket:b.Name,bucketCreated:&at,lifecycle:&rule,d:snapshotDescriptorV1{SnapshotFormatVersion:snapshotFormatVersion,CreatedAt:c.taken,SourceBucket:b.Name}}
        if b.Versioning{x.versioning=versioningEnabled}
        x,err=s.scopeReadViews(x,c.objs,c.hist,"",c.uploads[b.Name])
        if err!=nil{return nil,fmt.Errorf("bucket %s: %w",b.Name,err)}
        r:=RecoveryRoot{Kind:"bucket",ID:b.Name,Commitment:x.state,Objects:len(x.d.Entries),Versions:len(x.rows)}
        if x.leftOut!=nil{r.Uploads=x.leftOut.Uploads}
        out=append(out,r)
    }
    return out,nil
}

'''
s=s[:i]+helper+f+s[j:]
Path(sys.argv[2]).write_text(s)
