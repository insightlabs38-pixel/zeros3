import pathlib,sys,difflib
p=pathlib.Path(sys.argv[1]);old=p.read_text()
a='type miniSEED3NominalGroup struct{entries []miniSEED3NominalEntry;nodes []miniSEED3NominalNode;opaque []int}'
assert old.count(a)==1
s=old.replace(a,'type miniSEED3NominalGroup struct{entries []miniSEED3NominalEntry;nodes []miniSEED3NominalNode;opaque,prefixMax []int}')
a='''  if len(g.entries)==0{continue};g.nodes=make([]miniSEED3NominalNode,0,2*len(g.entries)-1)'''
assert s.count(a)==1
s=s.replace(a,'''  if len(g.entries)==0{continue}
  g.prefixMax=make([]int,len(g.entries));witness:=0
  for i,r:=range g.entries{if r.last.Cmp(g.entries[witness].last)>0{witness=i};g.prefixMax[i]=witness}
  g.nodes=make([]miniSEED3NominalNode,0,2*len(g.entries)-1)''')
s+='\n'+pathlib.Path(__file__).with_name('implementation.go.txt').read_text().strip()+'\n'
pathlib.Path(__file__).with_name('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
