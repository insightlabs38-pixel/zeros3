import pathlib,hashlib
p=pathlib.Path(__file__).parent;base=pathlib.Path('/workspace/scratch/59970b1bf780/zs-2521-src/zeros3.go');s=base.read_text()
assert hashlib.sha256(base.read_bytes()).hexdigest()=='7f7c41e3d05c7a8087e9658618dba6461df1aa8680828617da2f064bf1029367'
def rep(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a));s=s.replace(a,b,1)
rep('type RecoveryPlan struct {\n\tFormat', '''type RecoveryPlan struct {
 SourceCut string `json:"source_cut,omitempty"` // offline writer exclusion; external source coverage is read later
 Format''')
rep('if p.Format != recoveryFormat || p.Version != recoveryVersion {\n\t\treturn nil, recErr("%s is not a recovery plan of version %d", name, recoveryVersion)\n\t}', '''if p.Format!=recoveryFormat||p.Version!=recoveryVersion{return nil,recErr("%s is not a recovery plan of version %d",name,recoveryVersion)}
 if p.SourceCut!=""&&p.SourceCut!="exclusive-writer-lease"{return nil,recErr("%s has an unknown source cut declaration",name)}''')
rep('func makeRecoveryPlan(dir string, archives, domains []string) (*RecoveryPlan, error) {\n\ts, err := OpenStoreShared(dir)', '''func makeRecoveryPlan(dir string,archives,domains []string)(*RecoveryPlan,error){
 return makeRecoveryPlanCut(dir,archives,domains,false)
}

// The exact offline mode excludes cooperative native writers but opens the
// source read-only, not as an owner that can repair or seal its segments.
// A serving store keeps its usual advisory plan mode; exact offline capture
// is explicit because holding the writer lease delays a concurrent startup.
func makeRecoveryPlanCut(dir string, archives,domains []string, exact bool)(*RecoveryPlan,error){
 var w *storeLock
 if exact {
  // An existing store's writer lock directory must already exist. Do not
  // create it merely to take an exclusive read-only plan.
  f,e:=os.Open(filepath.Join(dir,writerLockDir))
  if e!=nil{return nil,e}
  for {e=syscall.Flock(int(f.Fd()),syscall.LOCK_EX|syscall.LOCK_NB);if e!=syscall.EINTR{break}}
  if e!=nil {f.Close();return nil,recErr("exact recovery plan requires the source's offline writer lease: %v",e)}
  w=&storeLock{f:f};defer func(){if w!=nil{w.release()}}()
  fireTestHook("recovery-plan-exclusive")
 }
 s, err := OpenStoreShared(dir)''')
rep('p, err := s.recoveryState()\n\tif err == nil && p.Settings.Protection != nil && len(p.Settings.Protection.Classes) > 0 {','''p,err:=s.recoveryState()
 if err==nil && exact {
  s.owners.idx.RLock();bad:=len(s.owners.bad);s.owners.idx.RUnlock()
  if bad!=0{err=recErr("exact plan cannot read %d owner records",bad)}else{p.SourceCut="exclusive-writer-lease"}
 }
 if err == nil && p.Settings.Protection != nil && len(p.Settings.Protection.Classes) > 0 {''')
rep('if cerr := s.Close(); err == nil {\n\t\terr = cerr\n\t}\n\tif err != nil {\n\t\treturn nil, err\n\t}\n\tif len(domains) > 0 {', '''if cerr:=s.Close();err==nil{err=cerr}
 if w!=nil {w.release();w=nil}
 if err!=nil{return nil,err}
 if len(domains)>0{''')
rep('  plan -store DIR [-domain DIR ...] [ARCHIVE...] -out PLAN','  plan -store DIR [-atomic] [-domain DIR ...] [ARCHIVE...] -out PLAN')
rep('unprotected := f.Bool("unprotected", false, "")','unprotected := f.Bool("unprotected", false, "")\n exact:=f.Bool("atomic",false,"require a read-only exclusive offline source writer lease for the plan")')
rep('f.Parse(args[1:])\n\tswitch args[0] {\n\tcase "plan":','f.Parse(args[1:])\n if *exact&&args[0]!="plan"{usage()}\n switch args[0] {\n case "plan":')
rep('p, err := makeRecoveryPlan(*dir, f.Args(), domains)','p, err := makeRecoveryPlanCut(*dir,f.Args(),domains,*exact)')
(p/'candidate.go.part').write_text(s)
