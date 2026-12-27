from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a='''	Plan        string   `json:"plan_sha256"`
	Store       string   `json:"store_id"`'''
b='''	Plan        string   `json:"plan_sha256"`
    ScopeBuckets []string `json:"scope_buckets,omitempty"`
    NotChecked []string `json:"not_checked,omitempty"`
	Store       string   `json:"store_id"`'''
assert s.count(a)==1;s=s.replace(a,b)
marker='// ---- restoring ----\n\ntype recoveryOptions struct {'
x='''// recoverBucketScope projects only the roots and bucket settings whose
// ownership is recorded directly in the plan. Global settings and other
// roots are deliberately outside this explicit partial check.
func (p *RecoveryPlan) recoverBucketScope(names map[string]bool) *RecoveryPlan {
    q := *p
    q.Roots = nil
    q.Settings = RecoverySettings{}
    for _, r := range p.Roots {
        if r.Kind == "bucket" && names[r.ID] || r.Kind == "snapshot" && names[r.Bucket] {
            q.Roots = append(q.Roots, r)
        }
    }
    for _, b := range p.Settings.Buckets {
        if names[b.Name] {q.Settings.Buckets = append(q.Settings.Buckets,b)}
    }
    return &q
}

func checkRecoveryBuckets(planFile, dir string, buckets []string) (RecoveryCheck,error) {
    p,err:=readRecoveryPlan(planFile)
    if err!=nil{return RecoveryCheck{},err}
    names:=map[string]bool{}
    for _, b := range buckets {
        if !slices.ContainsFunc(p.Settings.Buckets,func(x RecoveryBucket)bool{return x.Name==b}) ||
            !slices.ContainsFunc(p.Roots,func(x RecoveryRoot)bool{return x.Kind=="bucket" && x.ID==b}) {
            return RecoveryCheck{},recErr("bucket %s is not in the plan",b)
        }
        names[b]=true
    }
    if len(names)==0{return RecoveryCheck{},recErr("give at least one bucket")}
    s,err:=OpenStoreShared(dir)
    if err!=nil{return RecoveryCheck{},err}
    got,err:=s.recoveryState()
    if cerr:=s.Close();err==nil{err=cerr}
    if err!=nil{return RecoveryCheck{},err}
    c:=p.recoverBucketScope(names).compare(got.recoverBucketScope(names))
    c.ScopeBuckets=slices.Sorted(maps.Keys(names))
    c.NotChecked=[]string{"other buckets and snapshots","volume and tree roots","owners","tier policy","protection"}
    return c,nil
}

'''
assert s.count(marker)==1;s=s.replace(marker,x+marker,1)
a='''  check -plan PLAN -store DIR [-unprotected]   compare a store with the plan: missing, different and extra roots, settings'''
b=a+'''
  check -plan PLAN -store DIR -bucket NAME [-bucket NAME ...]
         compare selected whole buckets and their retained snapshots and bucket settings; other roots and global settings are not checked'''
assert s.count(a)==1;s=s.replace(a,b,1)
i=s.index('func runRecoveryCmd(');j=s.index('\n}\n',i)+2;f=s[i:j]
a='''	var domains, protect stringsFlag
	f.Var(&domains, "domain", "")'''
b='''	var domains, protect, buckets stringsFlag
    f.Var(&buckets, "bucket", "")
	f.Var(&domains, "domain", "")'''
assert f.count(a)==1;f=f.replace(a,b,1)
a='''	f.Parse(args[1:])
	switch args[0] {'''
b='''	f.Parse(args[1:])
    if len(buckets)>0 && (args[0]!="check" || *unprotected){usage()}
	switch args[0] {'''
assert f.count(a)==1;f=f.replace(a,b,1)
a='''		c, err := checkRecovery(*plan, *dir, accept...)
		fail(err)
		volPrint(c)'''
b='''        var c RecoveryCheck
        var err error
        if len(buckets)>0 {
            c,err=checkRecoveryBuckets(*plan,*dir,buckets)
        } else {
            c,err=checkRecovery(*plan,*dir,accept...)
        }
		fail(err)
		volPrint(c)'''
assert f.count(a)==1;f=f.replace(a,b,1)
s=s[:i]+f+s[j:];Path(sys.argv[2]).write_text(s)
