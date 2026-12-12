//go:build linux

package main

import(
 "cmp"
 "fmt"
 "os"
 "slices"
 "syscall"
 "testing"
)

func TestMA1760PinnedGroupedSnapshotAcrossCompaction(t *testing.T){
 g1CDCSpecific(t,"cdcbaseline")
 old,oldTarget:=agWanted,agTargetBytes
 agWanted,agTargetBytes=true,4<<10
 defer func(){agWanted,agTargetBytes=old,oldTarget}()
 l:=newAuthLab(t);defer l.close()
 s:=l.s
 var keys []string
 add:=func(i int){
  k:=fmt.Sprintf("snapshot/%04d",i)
  keys=append(keys,k)
  l.put(k,b5Text(uint64(i+73000),16<<10+(i%7)*1024))
  m:=l.man(k);d,e:=decodeHexSHA256(m.ObjectSHA256);mustOK(t,e)
  mustOK(t,s.authEnsurePin(&authObj{sha:d,man:m,bucket:"b",key:k}))
 }
 for i:=range 384{add(i)}
 legacy,e:=s.authLegacyFiles();mustOK(t,e)
 if len(legacy)!=0{t.Fatal("test requires genuinely grouped media")}
 mustOK(t,s.agRefresh())
 expected,e:=s.AuthorityStatus();mustOK(t,e)
 type entry struct{sha [32]byte;loc agLoc}
 var entries []entry
 files:=make(map[uint64]*os.File)
 defer func(){for _,f:=range files{f.Close()}}()
 x:=&s.auth.ag
 func(){
  x.mu.RLock()
  defer x.mu.RUnlock()
  for sha,loc:=range x.win{
   if loc.kind!=agRecordFrame{continue}
   entries=append(entries,entry{sha,loc})
   if files[loc.seq]!=nil{continue}
   g:=x.groups[loc.seq]
   if g==nil{t.Fatal("locating known native group")}
   syscall.ForkLock.RLock()
   fd,e:=syscall.Dup(int(g.f.Fd()))
   if e==nil{syscall.CloseOnExec(fd)}
   syscall.ForkLock.RUnlock()
   mustOK(t,e)
   files[loc.seq]=os.NewFile(uintptr(fd),"pinned native group")
  }
 }()
 if len(files)<4||len(entries)!=expected.Records{t.Fatalf("snapshot fixture groups=%d records=%d",len(files),len(entries))}
 for i:=384;i<448;i++{add(i)}
 var retire [][32]byte
 for _,k:=range keys[:300]{
  m:=l.man(k);d,e:=decodeHexSHA256(m.ObjectSHA256);mustOK(t,e)
  retire=append(retire,d);mustOK(t,s.DeleteObject("b",k));delete(l.want,k)
 }
 zero:=0
 p,e:=s.PlanHistoryPrune(historyPruneOptions{Bucket:"b",KeepLast:&zero});mustOK(t,e)
 mustOK(t,s.ApplyHistoryPrune(&p));mustOK(t,s.authRetireMany(retire,true))
 rep,e:=s.agCompact(false);mustOK(t,e)
 if rep.Compacted==0{t.Fatal("test did not replace old groups")}
 unlinked:=0
 for seq:=range files {
  if _,e:=os.Stat(s.agPath(seq));os.IsNotExist(e){unlinked++}else{mustOK(t,e)}
 }
 if unlinked==0{t.Fatal("no captured group was unlinked")}
 fresh,e:=s.AuthorityStatus();mustOK(t,e)
 if fresh.Records!=len(l.want)||fresh.Records==expected.Records{t.Fatal("native current status did not change")}
 slices.SortFunc(entries,func(a,b entry)int{return cmp.Or(cmp.Compare(a.loc.seq,b.loc.seq),cmp.Compare(a.loc.off,b.loc.off))})
 var copied int64;var calls,depth int
 forms:=map[string]int{}
 for i:=0;i<len(entries);{
  first:=entries[i].loc
  start,end:=first.off,first.off+first.n
  if end-start>64<<10{t.Fatal("snapshot test only uses bounded frames")}
  j:=i+1
  for j<len(entries){
   n:=entries[j].loc
   if n.seq!=first.seq||n.off!=end||n.off+n.n-start>64<<10{break}
   end=n.off+n.n;j++
  }
  window:=make([]byte,end-start)
  _,e:=files[first.seq].ReadAt(window,start);mustOK(t,e);calls++
  for _,r:=range entries[i:j]{
   off:=r.loc.off-start
   kind,p,n,ok:=agParse(window[off:off+r.loc.n])
   if !ok||kind!=agRecordFrame||n!=r.loc.n||agFrameSHA(kind,p)!=r.sha{t.Fatal("unchanged native frame checks failed")}
   rec,e:=unmarshalAuthRecord(p);mustOK(t,e)
   if rec.SHA!=r.sha{t.Fatal("old native record identity differs")}
   forms[[...]string{"","pin","rep","delta"}[rec.Form]]++
   depth=max(depth,int(rec.Depth));copied+=r.loc.n
  }
  i=j
 }
 if !mapsEqualStringInt(forms,expected.ByForm)||copied!=expected.RecordBytes||depth!=expected.MaxDepth{
  t.Fatal("pinned snapshot did not produce the exact old grouped status")
 }
 t.Logf("MA1760 row captured_groups=%d unlinked_groups=%d old_records=%d current_records=%d calls=%d old_record_bytes=%d",len(files),unlinked,len(entries),fresh.Records,calls,copied)
 l.close();l.open();l.exact("new state after group compaction")
}

func mapsEqualStringInt(a,b map[string]int)bool{
 if len(a)!=len(b){return false}
 for k,v:=range a{if w,ok:=b[k];!ok||v!=w{return false}}
 return true
}
