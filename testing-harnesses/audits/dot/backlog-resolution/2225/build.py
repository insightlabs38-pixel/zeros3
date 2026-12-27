from pathlib import Path
d=Path(__file__).parent
s=Path('/tmp/zs-base223/zeros3.go').read_text()
at=s.index('// ---- protocol buffers',s.index('func actSumOf('))
s=s[:at]+(d/'implementation.go.part').read_text()+'\n'+s[at:]
a=s.index('func (t *FileTree) actTrim(');b=s.index('// actWalk calls',a)
p=s[a:b]
p=p.replace('res.TrimmedBlobs++','''if sum,ok:=actSumOf(path.Base(info.Path));ok{
   mp:=actPath(actMappingDir,sum)
   if _,exists,err:=v.stat(mp);err!=nil{return err}else if exists{if err:=drop(path.Dir(mp),path.Base(mp));err!=nil{return err}}
  }
  res.TrimmedBlobs++''')
s=s[:a]+p+s[b:]
a=s.index('func (s *Store) actVerify(');b=s.index('// handleActions serves',a)
p=s[a:b]
p=p.replace('out.Named = len(named)','''if err==nil{
 err=actWalk(v.st,actMappingDir,func(name string,info FileTreeInfo)error{
  parent,ok:=actSumOf(name)
  if !ok||info.Path!=actPath(actMappingDir,parent){out.Bad=append(out.Bad,info.Path);return nil}
  m,_,e:=actMappingOf(rd,parent);if e!=nil {out.Bad=append(out.Bad,info.Path);return nil}
  fi,exists,e:=v.stat(actPath(actCASDir,parent));if e!=nil{return e}
  if !exists{out.Bad=append(out.Bad,info.Path);return nil}
  if _,_,e=actMappingProof(rd,m,&FileTreeFileReader{r:rd,Info:fi},false);e!=nil{out.Bad=append(out.Bad,info.Path)}
  return nil
 })
}
out.Named = len(named)''')
s=s[:a]+p+s[b:]
# Offline commands use existing exclusive captureOpen lock and JSON input.
a=s.index('func runActions(args []string)')
cli='''func runActionsMapping(args []string){
 cmd:=args[0];f:=flag.NewFlagSet("actions "+cmd,flag.ExitOnError)
 dir:=f.String("store","","stopped store directory");tree:=f.String("tree","","cache file tree ID")
 expect:=f.Uint64("expect",0,"expected head generation");gen:=f.Uint64("gen",0,"show historical generation")
 parent:=f.String("parent","","parent SHA-256");input:=f.String("file","","mapping JSON input")
 f.Parse(args[1:])
 fail:=func(e error){fmt.Fprintf(os.Stderr,"zeros3: actions %s: %v\\n",cmd,e);os.Exit(1)}
 if *dir==""||*tree==""||f.NArg()!=0||cmd=="mapping-register"&&(*input==""||*parent!=""||*gen!=0)||cmd!="mapping-register"&&(*parent==""||*input!="")||cmd=="mapping-restore"&&*gen!=0||cmd=="mapping-show"&&*expect!=0{fail(errActSet)}
 res,e:=func()(ActionsMappingInfo,error){
  s,done,e:=captureOpen(*dir,nil,cmd!="mapping-show");if e!=nil{return ActionsMappingInfo{},e}
  var r ActionsMappingInfo
  switch cmd{
  case "mapping-register":
   file,err:=os.Open(*input);if err!=nil{return r,errors.Join(err,done())};b,err:=io.ReadAll(io.LimitReader(file,actMaxMessage+1));file.Close()
   if err==nil&&len(b)>actMaxMessage{err=errActSet}
   var m ActionsMapping
   if err==nil{d:=json.NewDecoder(bytes.NewReader(b));d.DisallowUnknownFields();err=d.Decode(&m);if err==nil{var extra any;if d.Decode(&extra)!=io.EOF{err=errActSet}}}
   if err==nil{r,err=s.ActionsRegisterMapping(*tree,m,*expect)};e=err
  case "mapping-show":r,e=s.ActionsShowMapping(*tree,*gen,*parent)
  case "mapping-restore":r,e=s.ActionsRestoreMapping(*tree,*parent,*expect)
  }
  return r,errors.Join(e,done())
 }()
 if e!=nil{fail(e)};volPrint(res)
}

'''
s=s[:a]+cli+s[a:]
s=s.replace('func runActions(args []string) {\n','func runActions(args []string) {\nif len(args)>0&&slices.Contains([]string{"mapping-register","mapping-show","mapping-restore"},args[0]){runActionsMapping(args);return}\n',1)
needle='  trim -tree ID           drop results unused for -trim-days, and what then fits under -max-mib\n'
assert needle in s
s=s.replace(needle,needle+'''  mapping-register -store DIR -tree ID -file MAP.json   prove and publish ordered named blobs in a stopped store
  mapping-show -store DIR -tree ID -parent SHA256      inspect descriptor and current named occurrence count
  mapping-restore -store DIR -tree ID -parent SHA256   restore missing names from exact parent or ordered components
Mapping JSON: {"parent":"sha256 hex","size":N,"parts":[{"sha256":"sha256 hex","length":N}]}.
Mappings do not keep components alive; ordinary trim removes a mapping with its parent.
''',1)
(d/'modified.go').write_text(s)
