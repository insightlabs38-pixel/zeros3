from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('// TreeDiff is what differs')
s=s[:a]+Path(__file__).with_name('implementation.go.part').read_text()+s[a:]
q='  check TREE | digest TREE'
assert s.count(q)==1;s=s.replace(q,'  recoverable-record RECEIPT_TREE SPEC.json   record exact input and generated output identities (offline)\n  recoverable-check [-gen N] RECEIPT_TREE [CANDIDATE.json]  check exact roots and explicit regenerated outputs\n'+q,1)
q='"diff": {2, 2, false, false}, "merge": {2, 2, true, false},'
assert s.count(q)==1;s=s.replace(q,q+'\n "recoverable-record": {2,2,true,false}, "recoverable-check": {1,2,false,false},',1)
q='\tif cfg, ok := online(); ok {\n\t\tswitch {\n\t\tcase cmd == "bundle-export":'
assert s.count(q)==1;s=s.replace(q,'\tif cfg, ok := online(); ok {\n if cmd=="recoverable-record"||cmd=="recoverable-check"{treeFail(errors.New("recoverable artifact receipts are offline tree commands"))}\n\t\tswitch {\n\t\tcase cmd == "bundle-export":',1)
a=s.index('func (s *Store) treeCommand(');b=s.index('\n}\n',a)+2;f=s[a:b]
q='\tswitch cmd {\n\tcase "diff", "merge":'
assert f.count(q)==1
f=f.replace(q,'''\tswitch cmd {
 case "recoverable-record":
  data,err:=readBoundedFile(arg(1),captureMax);if err!=nil{return err}
  var spec RecoverableSpec;if err=readRecoverableJSON(data,&spec);err!=nil{return err}
  return show(s.FileTreeRecordRecoverable(arg(0),spec))
 case "recoverable-check":
  var candidate *TransactionFrom
  if len(args)>1{data,err:=readBoundedFile(arg(1),captureMax);if err!=nil{return err};candidate=&TransactionFrom{};if err=readRecoverableJSON(data,candidate);err!=nil{return err}}
  rec,err:=s.FileTreeCheckRecoverable(arg(0),a.gen,candidate)
  if err!=nil{return err}
  if err=show(rec,nil);err!=nil{return err}
  if !rec.SourceVerified||!rec.OutputsVerified{return errors.New("recoverable artifact receipt is not fully satisfied")}
  return nil
\tcase "diff", "merge":''',1)
s=s[:a]+f+s[b:]
Path(sys.argv[2]).write_text(s)
