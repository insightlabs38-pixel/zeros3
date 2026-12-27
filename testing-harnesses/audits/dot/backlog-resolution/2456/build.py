from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
q='\tSettings   RecoverySettings `json:"settings"`\n\tRoots      []RecoveryRoot'
assert s.count(q)==1;s=s.replace(q,'\tSettings   RecoverySettings `json:"settings"`\n    PoolDeclarations []RecoveryPoolDeclaration `json:"pool_declarations,omitempty"`\n\tRoots      []RecoveryRoot',1)
a=s.index('func readRecoveryPlan(');b=s.index('\n}\n',a)+2;f=s[a:b]
q='\treturn p, nil';assert f.count(q)==1;f=f.replace(q,'    if err:=recoveryValidatePools(p.Store,p.PoolDeclarations);err!=nil{return nil,err}\n'+q)
s=s[:a]+f+s[b:]
a=s.index('type RecoveryCheck struct {');b=s.index('\n}',a)
s=s[:b]+'\n\tPoolDeclarations string `json:"pool_declarations,omitempty"`'+s[b:]
q='\tc := RecoveryCheck{Plan: p.Sum, Store: got.Store, Roots: len(p.Roots)}'
assert s.count(q)==1;s=s.replace(q,q+'\n    if len(p.PoolDeclarations)>0{c.PoolDeclarations="recorded placement intent, not checked or applied"}',1)
a=s.index('func checkRecovery(planFile, dir string');b=s.index('\n}\n',a)+2;f=s[a:b]
q='func checkRecovery(planFile, dir string, accept ...string) (RecoveryCheck, error) {'
assert f.count(q)==1;f=f.replace(q,'''func checkRecovery(planFile,dir string,accept ...string)(RecoveryCheck,error){
 return checkRecoveryWithPools(planFile,dir,nil,accept...)
}
func checkRecoveryWithPools(planFile, dir string, files []string, accept ...string) (RecoveryCheck, error) {''',1)
q='\ts, err := OpenStoreShared(dir)'
f=f.replace(q,'''    var actual []RecoveryPoolDeclaration
    if len(files)>0{
     if len(p.PoolDeclarations)==0{return RecoveryCheck{},recErr("plan has no pool declaration")}
     actual,err=recoveryPoolFiles(p.Store,files);if err!=nil{return RecoveryCheck{},err}
    }
'''+q,1)
q='\treturn p.compare(got, accept...), nil';assert f.count(q)==1;f=f.replace(q,'''    c:=p.compare(got,accept...)
    if len(files)>0{
      want,err:=json.Marshal(p.PoolDeclarations);if err!=nil{return c,err}
      have,err:=json.Marshal(actual);if err!=nil{return c,err}
      c.PoolDeclarations="supplied placement declarations match; no pool contacted or activated"
      if !bytes.Equal(want,have){
       c.PoolDeclarations="supplied placement declarations differ; no pool contacted or activated"
       c.Different=append(c.Different,"pool placement declaration differs from the plan");c.Same=false
      }
    }
    return c,nil''',1)
s=s[:a]+Path(__file__).with_name('implementation.go.part').read_text()+'\n'+f+s[b:]
q='  plan -store DIR [-domain DIR ...] [ARCHIVE...] -out PLAN'
assert s.count(q)==1;s=s.replace(q,'  plan -store DIR [-domain DIR ...] [-pool-catalog FILE ...] [ARCHIVE...] -out PLAN',1)
q='  check -plan PLAN -store DIR [-unprotected]   compare a store with the plan: missing, different and extra roots, settings'
assert s.count(q)==1;s=s.replace(q,'  check -plan PLAN -store DIR [-unprotected] [-pool-catalog FILE ...] compare roots/settings and optional declared pool placement; never activates a pool',1)
a=s.index('func runRecoveryCmd(');b=s.index('\n}\n',a)+2;f=s[a:b]
q='var domains, protect stringsFlag';assert f.count(q)==1;f=f.replace(q,'var domains, protect, poolFiles stringsFlag\n f.Var(&poolFiles,"pool-catalog","explicit pool catalog for semantic declaration, repeatable")',1)
q='\tf.Parse(args[1:])';assert f.count(q)==1;f=f.replace(q,q+'\n if len(poolFiles)>0 && args[0]!="plan" && args[0]!="check"{usage()}',1)
q='\t\tp, err := makeRecoveryPlan(*dir, f.Args(), domains)\n\t\tfail(err)';assert f.count(q)==1;f=f.replace(q,q+'\n p.PoolDeclarations,err=recoveryPoolFiles(p.Store,poolFiles)\n fail(err)',1)
q='checkRecovery(*plan, *dir, accept...)';assert f.count(q)==1;f=f.replace(q,'checkRecoveryWithPools(*plan,*dir,poolFiles,accept...)',1)
s=s[:a]+f+s[b:]
Path(sys.argv[2]).write_text(s)
