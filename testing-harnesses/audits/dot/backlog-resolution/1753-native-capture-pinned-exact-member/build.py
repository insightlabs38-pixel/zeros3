from pathlib import Path
s=Path('/tmp/zs-base207/zeros3.go').read_text()
a=s.index('func (s *Store) captureSideAt(')
b=s.index('// captureSideNow',a)
old=s[a:b]
new='''func (s *Store) captureSideAt(series string, gen uint64) (*captureSide, error) {
 c,err:=s.CaptureAt(series,gen,false)
 if err!=nil{return nil,err}
 name:=fmt.Sprintf("%s@%d",c.Series,c.Generation)
 x:=&captureSide{name:name,members:c.Members,hold:newArchivePinned(),entries:make([][]snapshotEntryV1,len(c.Members)),open:make([]bool,len(c.Members))}
 sums:=map[string][32]byte{}
 for i:=range x.members{
  m:=&x.members[i]
  var have [32]byte
  root:=m.root()
  if m.Kind=="snapshot"{
    v:=x.hold.snaps[m.ID]
    if v==nil{
      v=&SnapshotView{s:s,unpin:s.snapPin(m.ID)}
      x.hold.snaps[m.ID]=v
      var frame []byte
      if v.d,frame,err=s.readSnapshotFrame(m.ID);err==nil{
        have=sha256.Sum256(frame)
        sums[m.ID]=have
      }
    }else{have=sums[m.ID]}
    if err==nil{x.entries[i]=v.d.Entries}
  }else if _,err=x.hold.open(s,&root);err==nil{
    if m.Kind=="volume"{have=x.hold.vols[volKey(m.ID,m.Generation)].root.commit}else{have=x.hold.trees[volKey(m.ID,m.Generation)].root.commit}
  }
  if err==nil&&hex.EncodeToString(have[:])!=m.Commitment{err=fmt.Errorf("the store holds a different %s under this ID",m.Kind)}
  if err!=nil{x.hold.close();return nil,fmt.Errorf("%w: not all of capture %s is there: %s: %v",errVolumeConflict,name,m.Name,err)}
 }
 return x,nil
}

'''
s=s[:a]+new+s[b:]
Path('/tmp/zs-resume/studies/1753/modified.go.txt').write_text(s)
# Keep the actual original helper for paired test oracle, renamed only.
Path('/tmp/zs-resume/studies/1753/stock-helper.txt').write_text(old.replace('captureSideAt(','captureSideAtStock1753(',1))
