from pathlib import Path
import sys,subprocess,difflib
p=Path(__file__).parent;old=Path(sys.argv[1]).read_text()
anchor='// ftNeedsOf is ftNeeds in the order of the map\'s keys, by file and offset, with repeats. The map nodes among them are noted in inner.'
assert old.count(anchor)==1
part=r'''
// FileTreeIndexedPack describes direct indexed locations of named chunks
// from one immutable tree. Bytes is the locator's sealed pack file length,
// not local allocated bytes, remote availability or a portable restore cost.
// An open segment has no sealed length. PreferredChunks counts index choice,
// not the actual CAS read winner (which may be a loose or alternate copy).
type FileTreeIndexedPack struct{
 Tier,ID string
 Open bool
 Bytes int64
 IndexedRecords,PreferredChunks int64
 StoredPayloadBytes int64
}

// FileTreeIndexedPackInventory is an observational direct index projection,
// not a complete recovery/availability proof. It does not include transitive
// codec references, unrelated authority metadata, loose/virtual resolution,
// coding placement, or actual pack integrity checks.
type FileTreeIndexedPackInventory struct{
 Tree string
 Generation uint64
 Root [32]byte
 NamedChunks,IndexedChunks,UnindexedChunks int64
 NamedLogicalBytes int64
 Packs []FileTreeIndexedPack
}

// FileTreeDirectIndexedPacks traverses the standard exact root closure,
// including map nodes, then projects all current indexed copies against one
// pack state. maxChunks optionally bounds output classification work after
// the existing closure traversal; zero uses no added bound. Retain no
// locator across a repack; recompute for a fresh observable inventory.
func (s *Store) FileTreeDirectIndexedPacks(ctx context.Context,tree string,generation uint64,maxChunks int)(out FileTreeIndexedPackInventory,err error){
 fail:=func(e error)(FileTreeIndexedPackInventory,error){return FileTreeIndexedPackInventory{},e}
 if maxChunks<0{return fail(fmt.Errorf("negative direct pack inventory budget"))}
 if e:=ctx.Err();e!=nil{return fail(e)}
 r,e:=s.FileTreeOpenReader(tree,generation);if e!=nil{return fail(e)};defer r.Close()
 needs,e:=s.ftNeeds(r.root,nil);if e!=nil{return fail(e)}
 if maxChunks>0&&len(needs)>maxChunks{return fail(fmt.Errorf("direct pack inventory chunk budget"))}
 done:=s.beginRead();defer done()
 st:=s.packSnap()
 rows:=map[int32]*FileTreeIndexedPack{}
 row:=func(loc packLoc)(*FileTreeIndexedPack,error){
  if loc.pack<0||int(loc.pack)>=len(st.packs){return nil,fmt.Errorf("invalid direct pack locator")}
  p:=st.packs[loc.pack]
  if p.tier!=loc.tier{return nil,fmt.Errorf("direct pack locator tier mismatch")}
  if v:=rows[loc.pack];v!=nil{return v,nil}
  v:=&FileTreeIndexedPack{Tier:p.tier.String(),ID:p.id,Open:p.open,Bytes:p.size}
  if p.open{v.Bytes=0}
  rows[loc.pack]=v;return v,nil
 }
 out.Tree,out.Generation,out.Root=r.root.Tree,r.root.Gen,r.root.Commitment()
 out.NamedChunks=int64(len(needs))
 var locs []packLoc
 for _,n:=range needs{
  if e:=ctx.Err();e!=nil{return fail(e)}
  if out.NamedLogicalBytes>math.MaxInt64-int64(n.length){return fail(fmt.Errorf("direct pack inventory overflow"))}
  out.NamedLogicalBytes+=int64(n.length)
  locs=st.appendLocs(locs[:0],n.sha)
  best,ok:=st.lookup(n.sha)
  if len(locs)==0{
   if ok{return fail(fmt.Errorf("direct pack index inconsistent"))};out.UnindexedChunks++;continue
  }
  if !ok{return fail(fmt.Errorf("direct pack index inconsistent"))}
  out.IndexedChunks++
  found:=false
  for _,l:=range locs{
   if l.logical!=n.length{return fail(fmt.Errorf("direct pack length mismatch"))}
   v,e:=row(l);if e!=nil{return fail(e)}
   if v.StoredPayloadBytes>math.MaxInt64-int64(l.stored){return fail(fmt.Errorf("direct pack inventory overflow"))}
   v.IndexedRecords++;v.StoredPayloadBytes+=int64(l.stored)
   if l==best&&!found{found=true;v.PreferredChunks++}
  }
  if !found{return fail(fmt.Errorf("direct pack preferred locator missing"))}
 }
 out.Packs=make([]FileTreeIndexedPack,0,len(rows))
 for _,v:=range rows{out.Packs=append(out.Packs,*v)}
 slices.SortFunc(out.Packs,func(a,b FileTreeIndexedPack)int{
  if c:=strings.Compare(a.Tier,b.Tier);c!=0{return c};return strings.Compare(a.ID,b.ID)
 })
 if e:=ctx.Err();e!=nil{return fail(e)}
 return out,nil
}

'''
part=subprocess.check_output(['gofmt'],input=('package main\n'+part).encode()).decode().split('package main\n',1)[1].strip('\n')+'\n\n'
new=old.replace(anchor,part+anchor)
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),new.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
