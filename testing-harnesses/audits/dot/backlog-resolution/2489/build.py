from pathlib import Path
import subprocess,sys
s=Path(sys.argv[1]).read_text()
def one(a,b):
 global s
 assert s.count(a)==1,a[:120]
 s=s.replace(a,b,1)
one('func (s *Store) protectCapture(c *protCapture) (*protCut, error) {',Path(__file__).with_name('capture.go.part').read_text()+'\nfunc (s *Store) protectCapture(c *protCapture) (*protCut, error) {')
a=s.index('func (s *Store) protectCapture(');b=s.index('\n}\n',a)+2;f=s[a:b]
q='\treturn cut, nil';assert f.count(q)==1;f=f.replace(q,'\tif err:=s.captureOwnerClosure(c);err!=nil{return nil,err}\n'+q,1);s=s[:a]+f+s[b:]
one('func makeProtectedRecoveryPlan(ctx context.Context, domains []string, set string) (*RecoveryPlan, error) {',Path(__file__).with_name('planner.go.part').read_text()+'\nfunc makeProtectedRecoveryPlan(ctx context.Context, domains []string, set string) (*RecoveryPlan, error) {')
a=s.index('func makeProtectedRecoveryPlan(');b=s.index('\n}\n',a)+2;f=s[a:b]
q='\tp, err := s.recoveryState()';assert f.count(q)==1
f=f.replace(q,'''    ids,err:=s.rootIDs(fileTreeKind)
    if err!=nil{s.Close();return nil,err}
    var heads []*FileTreeRoot
    for _,id:=range ids{
        if !isOwnerID(id){continue}
        root,err:=s.FileTreeRootAt(id,0);if err!=nil{s.Close();return nil,err}
        heads=append(heads,root)
    }
    if len(heads)>0{
        if err:=s.Close();err!=nil{return nil,err}
        if err:=protectedPlanOwnerCopies(ctx,m,stage,heads);err!=nil{return nil,err}
        s,err=OpenStoreShared(stage)
        if err!=nil{return nil,recErr("protected owner metadata cannot open independently: %v",err)}
    }
'''+q,1);s=s[:a]+f+s[b:]
Path(sys.argv[2]).write_text(s)
subprocess.run(["gofmt","-w",sys.argv[2]],check=True)
