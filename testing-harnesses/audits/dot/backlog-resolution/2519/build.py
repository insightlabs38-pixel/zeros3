import pathlib,hashlib
p=pathlib.Path(__file__).parent;base=pathlib.Path('/workspace/scratch/59970b1bf780/zs-2519-src/zeros3.go');s=base.read_text()
assert hashlib.sha256(base.read_bytes()).hexdigest()=='566a832baa19dc0a96aeaf194949a42b93340cd544af681af3efbd5438894230'
def rep(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a));s=s.replace(a,b,1)
rep('// runRecovery restores the plan\'s store into dest, which must not exist.', '''// A domain-only run needs no externally prepared plan. Derive the declaration from the
// exact captured metadata, and publish its sealed bytes with the existing staging
// marker before doing any body restoration. A retry never adopts a newer generation.
const recoveryAutoPlan = "PLAN.json"

func runProtectedRecovery(ctx context.Context, dest,set string,o recoveryOptions)(RecoveryCheck,error) {
 if len(o.Domains)==0 || len(o.Archives)!=0 {return RecoveryCheck{},recErr("automatic recovery needs only its source domains")}
 dest,e:=filepath.Abs(dest)
 if e!=nil {return RecoveryCheck{},e}
 if _,e=os.Lstat(dest);!os.IsNotExist(e){return RecoveryCheck{},recErr("%s exists",dest)}
 stage:=dest+recoveryStageExt
 plan:=filepath.Join(stage,recoveryAutoPlan)
 if fi,e:=os.Lstat(stage);e==nil {
  if !fi.IsDir(){return RecoveryCheck{},recErr("%s is not a recovery directory",stage)}
  p,e:=readRecoveryPlan(plan)
  if e!=nil{return RecoveryCheck{},recErr("automatic recovery cannot read its saved plan; an existing manual recovery needs its original -plan: %v",e)}
  b,e:=os.ReadFile(filepath.Join(stage,recoveryMarker));var m recoveryMark
  if e!=nil||json.Unmarshal(b,&m)!=nil||m.Plan!=p.Sum||p.ProtectedOrigin==nil||(set!=""&&p.ProtectedOrigin.Set!=set) {
   return RecoveryCheck{},recErr("saved automatic recovery plan disagrees with its staging identity or source set")
  }
 } else if !os.IsNotExist(e) {return RecoveryCheck{},e} else {
  p,e:=makeProtectedRecoveryPlan(ctx,o.Domains,set)
  if e!=nil{return RecoveryCheck{},e}
  b,e:=p.seal();if e!=nil{return RecoveryCheck{},e}
  if e=ctx.Err();e!=nil{return RecoveryCheck{},e}
  parent:=filepath.Dir(stage)
  if e=os.MkdirAll(parent,0755);e!=nil{return RecoveryCheck{},e}
  tmp,e:=os.MkdirTemp(parent,".zeros3-recovery-plan-");if e!=nil{return RecoveryCheck{},e}
  defer os.RemoveAll(tmp)
  if e=writeFileDurable(tmp,filepath.Join(tmp,recoveryAutoPlan),append(b,'\\n'));e!=nil{return RecoveryCheck{},e}
  m,e:=json.Marshal(recoveryMark{p.Sum});if e!=nil{return RecoveryCheck{},e}
  if e=writeFileDurable(tmp,filepath.Join(tmp,recoveryMarker),m);e!=nil{return RecoveryCheck{},e}
  if e=syncDir(tmp);e!=nil{return RecoveryCheck{},e}
  fireTestHook("recovery-auto-before-publish")
  if _,e=os.Lstat(stage);!os.IsNotExist(e){return RecoveryCheck{},recErr("%s exists",stage)}
  if e=ctx.Err();e!=nil{return RecoveryCheck{},e}
  if e=os.Rename(tmp,stage);e!=nil{return RecoveryCheck{},e}
  if e=syncDir(parent);e!=nil{return RecoveryCheck{},e}
  fireTestHook("recovery-auto-published")
 }
 return runRecovery(plan,dest,o)
}

// runRecovery restores the plan's store into dest, which must not exist.''')
rep('  plan-protected -domain DIR ... [-set ID] -out PLAN   derive metadata-only plan; never certifies bodies   read the store (also while it is served) and which roots the archives,','  plan-protected -domain DIR ... [-set ID] -out PLAN   derive metadata-only plan; never certifies bodies\n  run -store NEW -domain DIR ... [-set ID] [-protect-domain DIR ...] [-unprotected]\n         derive and durably stage the exact protected plan automatically, then restore and verify it.\n         The explicit plan command reads the store (also while it is served) and which roots the archives,')
rep('set := f.String("set", "", "protected generation set for plan-protected")','set := f.String("set", "", "protected generation set for plan-protected or automatic domain recovery")')
rep('if *set != "" && args[0] != "plan-protected" {\n\t\tusage()\n\t}', 'if *set != "" && args[0] != "plan-protected" && !(args[0]=="run" && *plan=="") {\n usage()\n }')
rep('case "run":\n\t\tif *plan == "" || *dir == "" {\n\t\t\tusage()\n\t\t}\n\t\tc, err := runRecovery(*plan, *dir, recoveryOptions{Archives: f.Args(), Domains: domains, Protect: protect, Unprotected: *unprotected})\n\t\tvolPrint(c)\n\t\tfail(err)', '''case "run":
  if *dir=="" {usage()}
  o:=recoveryOptions{Archives:f.Args(),Domains:domains,Protect:protect,Unprotected:*unprotected}
  if *plan=="" {
   if len(domains)==0||f.NArg()>0||*out!=""{usage()}
   ctx,stop:=signal.NotifyContext(context.Background(),os.Interrupt,syscall.SIGTERM);defer stop()
   c,e:=runProtectedRecovery(ctx,*dir,*set,o);volPrint(c);fail(e)
  } else {c,e:=runRecovery(*plan,*dir,o);volPrint(c);fail(e)}''')
(p/'candidate.go.part').write_text(s)
