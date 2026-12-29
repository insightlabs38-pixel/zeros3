from pathlib import Path
import sys,difflib,subprocess
p=Path(__file__).parent;old=Path(sys.argv[1]).read_text()
a=old.index('func (t *FileTree) drop(ino uint64) error {')
b=old.index('// forget drops',a)
s=old[a:b]
s=s.replace('func (t *FileTree) drop(ino uint64) error {','''func (t *FileTree) drop(ino uint64) error {
 return t.dropExtentPaged(ino,t.readDeleteExtentPage)
}

const ftDeleteExtentPage = 256

// Snapshot one ordered page before mutating the working map. An iterator may
// discover a following-node error while advancing after its current row.
func (t *FileTree) readDeleteExtentPage(ino uint64, off int64, page []ftExt)([]ftExt,error){
 it:=t.st.view.iter(ftExtentKey(ino,off+1))
 prefix:=ftKey(ino,ftKindExtent)
 for len(page)<ftDeleteExtentPage && it.next() && strings.HasPrefix(it.key,prefix) {
  e,err:=ftDecodeExtent(it.key,it.val);if err!=nil{return nil,err}
  page=append(page,e)
 }
 if err:=it.err();err!=nil{return nil,err}
 return page,nil
}

func (t *FileTree) dropExtentPaged(ino uint64, page func(uint64,int64,[]ftExt)([]ftExt,error))(err error){''')
x=s.index('\tif in.typ == ftFile {\n\t\text, err :=');y=s.index('\n\tif t.meta {',x)
s=s[:x]+''' if in.typ==ftFile {
  if f!=nil&&f.handles>0 {
   // Open handles retain the complete old extent view exactly as before.
   ext,err:=t.st.view.extents(ino,0,ftMaxFile);if err!=nil{return err}
   f.lost=&ftView{s:t.st.s,delta:&ftRows{}}
   for i:=range ext{f.lost.delta.set(ftExtentKey(ino,ext[i].end),ext[i].encode())}
   for i:=range ext{delta.set(ftExtentKey(ino,ext[i].end),nil);t.dead+=ext[i].n}
  }else{
   // The entry/counts have already changed. Even a path/errno failure
   // cannot be treated as an ordinary pre-mutation refusal from here.
   defer func(){if err!=nil&&t.broken==nil{t.broken=err}}()
   var ext []ftExt
   for off:=int64(0);;{
    ext,err=page(ino,off,ext[:0]);if err!=nil{return err}
    for i:=range ext{delta.set(ftExtentKey(ino,ext[i].end),nil);t.dead+=ext[i].n}
    if len(ext)<ftDeleteExtentPage{break}
    off=ext[len(ext)-1].end
    clear(ext)
   }
  }
 }'''+s[y:]
part=subprocess.check_output(['gofmt'],input=('package main\n\n'+s).encode()).decode().split('package main\n\n',1)[1]
new=old[:a]+part+'\n'+old[b:]
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),new.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
