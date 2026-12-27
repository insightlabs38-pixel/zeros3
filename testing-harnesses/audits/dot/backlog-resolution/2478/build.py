from pathlib import Path
import sys,subprocess
s=Path(sys.argv[1]).read_text()
def one(a,b):
 global s
 assert s.count(a)==1,a[:160]
 s=s.replace(a,b,1)
a='\tSettings   RecoverySettings `json:"settings"`\n\tRoots      []RecoveryRoot'
one(a,'\tSettings   RecoverySettings `json:"settings"`\n\tProtectedOrigin *RecoveryProtectedOrigin `json:"protected_origin,omitempty"`\n\tRoots      []RecoveryRoot')
a='func (p *RecoveryPlan) recoveryDomains(domains []string) error {'
one('// recoveryDomains adds the newest generation of the store\'s domains as a source: it holds the whole store as of its cut.\n'+a,Path(__file__).with_name('implementation.go.part').read_text()+'\n// recoveryDomains adds the newest generation of the store\'s domains as a source: it holds the whole store as of its cut.\n'+a)
a=s.index('func readRecoveryPlan(');b=s.index('\n}\n',a)+2;f=s[a:b];q='\treturn p, nil';assert f.count(q)==1;f=f.replace(q,'\tif err:=p.checkProtectedOrigin();err!=nil{return nil,err}\n'+q);s=s[:a]+f+s[b:]
a='func protectRestore(ctx context.Context, domains []string, set, dest string) (rep protRestoreReport, vr VerifyResult, err error) {'
one(a,a+'''
\treturn protectRestoreExpected(ctx,domains,set,dest,nil)
}
func protectRestoreExpected(ctx context.Context, domains []string, set, dest string, expected *RecoveryProtectedOrigin) (rep protRestoreReport, vr VerifyResult, err error) {''')
q='''\tif g.Set != set {
\t\treturn rep, vr, errors.New("protect restore: the generation belongs to another set")
\t}'''
one(q,q+'''
\tif expected!=nil && !expected.matches(g,set){return rep,vr,errors.New("protect restore: newest source generation differs from the protected plan declaration")}''')
q='\tif dest, err = filepath.Abs(dest); err != nil {'
a=s.index('func runRecovery(');b=s.index('\n}\n',a)+2;f=s[a:b]
assert f.count(q)==1
f=f.replace(q,'\tif p.ProtectedOrigin != nil && len(o.Domains) == 0 {return c,recErr("a protected-generation plan requires its source domains")}\n'+q,1)
s=s[:a]+f+s[b:]
q='\t\t\t_, vr, err := protectRestore(context.Background(), o.Domains, "", dir)'
one(q,'''\t\t\tset:="";if p.ProtectedOrigin!=nil{set=p.ProtectedOrigin.Set}
\t\t\t_, vr, err := protectRestoreExpected(context.Background(), o.Domains, set, dir,p.ProtectedOrigin)''')
q='  plan -store DIR [-domain DIR ...] [ARCHIVE...] -out PLAN'
one(q,q+'\n  plan-protected -domain DIR ... [-set ID] -out PLAN   derive metadata-only plan; never certifies bodies')
a=s.index('func runRecoveryCmd(');b=s.index('\n}\n',a)+2;f=s[a:b]
q='\tunprotected := f.Bool("unprotected", false, "")';assert f.count(q)==1;f=f.replace(q,q+'\n set:=f.String("set","","protected generation set for plan-protected")',1)
q='\tf.Parse(args[1:])';assert f.count(q)==1;f=f.replace(q,q+'\n if *set!=""&&args[0]!="plan-protected"{usage()}',1)
q='\tcase "run":';assert f.count(q)==1;f=f.replace(q,'''    case "plan-protected":
        if *dir!=""||*out==""||*plan!=""||len(domains)==0||len(protect)>0||*unprotected||f.NArg()>0{usage()}
        ctx,stop:=signal.NotifyContext(context.Background(),os.Interrupt,syscall.SIGTERM);defer stop()
        p,err:=makeProtectedRecoveryPlan(ctx,domains,*set);fail(err)
        b,err:=p.seal();fail(err)
        fail(writeFileDurable(filepath.Dir(*out),*out,append(b,'\\n')))
        volPrint(struct{Plan string `json:"plan_sha256"`;Roots int `json:"roots"`;Origin *RecoveryProtectedOrigin `json:"protected_origin"`}{p.Sum,len(p.Roots),p.ProtectedOrigin})
'''+q,1)
s=s[:a]+f+s[b:]
Path(sys.argv[2]).write_text(s)
subprocess.run(["gofmt","-w",sys.argv[2]],check=True)
