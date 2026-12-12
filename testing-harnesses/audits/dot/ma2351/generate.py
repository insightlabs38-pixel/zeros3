from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1])
subprocess.run([sys.executable,str(Path(__file__).resolve().parent.parent/'ma2349'/'generate.py'),str(p)],check=True)
s=p.read_text();a=s.index('func (s *Store) remoteOffload(');z=s.index('var planned int64',a);q=s[a:z]
def repl(a,b):
 global q
 assert q.count(a)==1,(a,q.count(a))
 q=q.replace(a,b)
repl('lazy:=mode==1||mode==4','lazy:=mode==1||mode==4||mode==5')
repl('inline:=mode==3||mode==4','''inline:=mode==3||mode==4||mode==5
 var selected map[string]struct{}
 if mode==5&&len(opt.IDs)>0{
  selected=make(map[string]struct{},len(opt.IDs))
  for _,id:=range opt.IDs{selected[id]=struct{}{}}
 }
 isSelected:=func(id string)bool{
  if selected==nil{return len(opt.IDs)==0||slices.Contains(opt.IDs,id)}
  _,ok:=selected[id]
  return ok
 }''')
repl('   if inline{\n    v:=smallOwners[loc.pack]', '   if selected!=nil&&!isSelected(st.packs[loc.pack].id){continue}\n   if inline{\n    v:=smallOwners[loc.pack]')
repl('len(opt.IDs) > 0 && !slices.Contains(opt.IDs, p.id)','!isSelected(p.id)')
p.write_text(s[:a]+q+s[z:])
