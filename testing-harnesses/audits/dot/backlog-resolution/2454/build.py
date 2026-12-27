from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('// TreeDiff is what differs')
s=s[:a]+Path(__file__).with_name('implementation.go.part').read_text()+s[a:]
a='  check TREE | digest TREE'
assert s.count(a)==1;s=s.replace(a,'  causal-revert [-apply] TREE TRACE.json    plan or publish a declared flat-file causal rollback (offline only)\n'+a,1)
a='"diff": {2, 2, false, false}, "merge": {2, 2, true, false},'
assert s.count(a)==1;s=s.replace(a,a+'\n "causal-revert": {2,2,true,false},',1)
a='\ttrack             string\n}'
assert s.count(a)==1;s=s.replace(a,'\ttrack             string\n causalApply bool\n}',1)
a='\tf.BoolVar(&a.merge.Plan, "plan", false, "merge: say what would happen, change nothing")'
assert s.count(a)==1;s=s.replace(a,a+'\n if cmd=="causal-revert"{f.BoolVar(&a.causalApply,"apply",false,"publish the exact checked rollback as one generation")}',1)
a='\tif cfg, ok := online(); ok {\n\t\tswitch {\n\t\tcase cmd == "bundle-export":'
assert s.count(a)==1;s=s.replace(a,'\tif cfg, ok := online(); ok {\n if cmd=="causal-revert"{treeFail(errors.New("causal-revert is an offline tree command"))}\n\t\tswitch {\n\t\tcase cmd == "bundle-export":',1)
a='\tswitch cmd {\n\tcase "diff", "merge":\n\t\treturn treeBranches'
j=s.index('func (s *Store) treeCommand(');end=s.index('\n}\n',j)+2;f=s[j:end];assert f.count(a)==1;f=f.replace(a,'''\tswitch cmd {
 case "causal-revert":
  q,err:=readFileTreeCausalTrace(arg(1));if err!=nil{return err}
  if q.Tree!=arg(0){return fmt.Errorf("%w: trace belongs to another tree",errVolumeArgument)}
  return show(s.FileTreeCausalRevert(q,a.causalApply))
\tcase "diff", "merge":
\t\treturn treeBranches''',1)
s=s[:j]+f+s[end:]
Path(sys.argv[2]).write_text(s)
