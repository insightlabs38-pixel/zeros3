import pathlib,sys,subprocess,difflib
p=pathlib.Path(__file__).parent
old=pathlib.Path(sys.argv[1]).read_text()
ref=pathlib.Path('studies/3847/regression_test.go').read_text()
helper=ref[ref.index('func directWorksetRows3847('):].replace('directWorksetRows3847(w *FileTree, source *FileTreeReader, keep map[string]bool, selected *int)','ftProjectRows(w *FileTree, source *FileTreeReader, keep map[string]bool)').replace('\n\t\t*selected++','')
helper=helper.replace('type chosen struct {\n\t\tino uint64\n\t\ttyp uint8\n\t\tin  ftInode\n\t}', 'type chosen struct {\n ino uint64\n typ uint8\n}').replace('chosen{ino, typ, in}','chosen{ino, typ}')
helper=helper.replace('linkCounts[ino]++','if linkCounts[ino]==math.MaxUint32 {return fmt.Errorf("tree project: link count overflow")};linkCounts[ino]++')
helper=helper.replace('for _, x := range ext {\n\t\t\t\tif x.flags == ftWoven || x.end > in.size {','var last int64\n\t\t\tfor _, x := range ext {\n\t\t\t\tif x.flags == ftWoven || x.end > in.size || x.start() < last {').replace('w.st.view.delta.set(ftExtentKey(ino, x.end), x.encode())','w.st.view.delta.set(ftExtentKey(ino, x.end), x.encode())\n\t\t\t\tlast=x.end')
entry='''// FileTreeProject publishes an independent tree containing exactly the listed
// ordinary paths and their ancestors. Naming a directory selects its metadata,
// not its descendants; an empty list selects only the source root directory.
// Paths follow ordinary FileTree path syntax. Shared file names retain only
// their selected link count. This is a projection, not a merge ancestor.
// Woven roots and selected special files are not supported by this operation.
func (s *Store) FileTreeProject(id string, gen uint64, paths []string) (*FileTreeRoot, error) {
 rd,err:=s.FileTreeOpenReader(id,gen)
 if err!=nil{return nil,err}
 defer rd.Close()
 defer s.beginOp()()
 if rd.root.woven{return nil,fmt.Errorf("tree project: woven source requires a separate projection")}
 keep:=map[string]bool{"":true}
 for _,p:=range paths {
  names,err:=ftSplit("project",p);if err!=nil{return nil,err}
  for i:=1;i<=len(names);i++{keep[strings.Join(names[:i],"/")]=true}
 }
 w,err:=s.fileTreeNew();if err!=nil{return nil,err}
 defer w.Close()
 if err=w.write(func()error{return ftProjectRows(w,rd,keep)});err!=nil{return nil,err}
 if err=s.ownDerived("tree",id,"tree",w.id);err!=nil{return nil,err}
 return w.Commit()
}

'''
helper='// ftProjectRows copies only committed selected metadata and immutable extent references.\n'+helper
part=subprocess.check_output(['gofmt'],input=('package main\n\n'+entry+helper).encode()).decode().split('package main\n\n',1)[1]
mark='func (s *Store) ftPublish(r *FileTreeRoot, commit func()) error'
# Insert after existing adopt helper, before ftPublish.
assert old.count(mark)==1
s=old.replace(mark,part+'\n'+mark)
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
