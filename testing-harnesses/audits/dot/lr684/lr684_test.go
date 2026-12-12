//go:build linux

package main

import (
 "bytes"
 "maps"
 "crypto/sha256"
 "fmt"
 "os"
 "path/filepath"
 "slices"
 "syscall"
 "testing"
)

func TestLR684AuthorityDiscardBound(t *testing.T) {
 paths,e:=filepath.Glob(filepath.Join(os.Getenv("LR631_CORPUS"),"curl-*.tar.gz")); if e!=nil||len(paths)!=4 {t.Fatal("official curl corpus",e)}
 data:=lr651Tar(t,paths[1])
 var names []string
 for k,v:=range data { if len(v)>=32<<10 {names=append(names,k)} }; slices.Sort(names)
 if len(names)<10 {t.Fatal("need at least 10 public files")}
 b9Grouped(t,128<<10)
 l:=newAuthLab(t)
 var records []*authRecord
 for i,k:=range names[:10] {
   body:=data[k][:32<<10]
   l.put(fmt.Sprintf("object-%02d",i),body)
   rec:=&authRecord{SHA:sha256.Sum256(body),Size:int64(len(body)),Form:authFormPin}
   for j:=0;j<len(body);j+=1024 {v:=body[j:j+1024]; h,e:=l.s.casWrite(v);mustOK(t,e);rec.Pieces=append(rec.Pieces,authPiece{h,int64(len(v))})}
   records=append(records,rec)
 }
 // Keep a few winners in old groups, retire a few with existing raw bodies,
 // and overwrite the hot subset across multiple group boundaries.
 for n:=0;n<156;n++ {
  for j,r:=range records {
   if n>0 && j>=6 && (n<140 || j>=8) {continue}
   r.Gen++; mustOK(t,l.s.authPublish(r))
  }
 }
 for _,r:=range records[:3] {mustOK(t,l.s.authRetire(r.SHA))}
 l.close()
 l.open()
 mustOK(t,l.s.agRefresh())
 x:=&l.s.auth.ag
 var modelBefore, shadowBefore, shadowAfter, touched int64
 var victimsBefore int64
 var retainedByCRC int64
 const block=4096
 for _,seq:=range slices.Sorted(maps.Keys(x.groups)) {
   g:=x.groups[seq]
   source,e:=os.ReadFile(l.s.agPath(seq));mustOK(t,e)
   meta,e:=os.Stat(l.s.agPath(seq));mustOK(t,e)
   modelBefore+=meta.Sys().(*syscall.Stat_t).Blocks*512
   if !g.sealed||len(g.damaged)!=0 {continue}
   victimsBefore+=meta.Sys().(*syscall.Stat_t).Blocks*512
   ents,_,_,dmg:=agScan(source[:g.end],seq,agHeaderLen);if len(dmg)!=0 {t.Fatal(dmg)}
   dead:=make([]int,len(source)/block)
   for _,ent:=range ents{
     if ent.loc==x.win[ent.sha] {continue}
     a,b:=ent.loc.off,ent.loc.off+ent.loc.n
     for j:=a/block;j<=(b-1)/block&&j<int64(len(dead));j++ {
       dead[j]+=int(min(b,(j+1)*block)-max(a,j*block))
     }
   }
   f,e:=os.CreateTemp(os.Getenv("TMPDIR"),"layout-control-");mustOK(t,e)
   n,e:=f.Write(source);mustOK(t,e);if n!=len(source) {t.Fatal("short write")}
   mustOK(t,f.Sync());st,e:=f.Stat();mustOK(t,e);shadowBefore+=st.Sys().(*syscall.Stat_t).Blocks*512
   holes:=0
   for a:=0;a<len(dead);{
     if dead[a]!=block {a++;continue}
     b:=a+1;for b<len(dead)&&dead[b]==block {b++}
     mustOK(t,syscall.Fallocate(int(f.Fd()),0x03,int64(a*block),int64((b-a)*block)))
     holes+=b-a;a=b
   }
   mustOK(t,f.Sync());st,e=f.Stat();mustOK(t,e);shadowAfter+=st.Sys().(*syscall.Stat_t).Blocks*512
   f.Close()
   target,e:=os.ReadFile(f.Name());mustOK(t,e)
   for j,b:=range source {
     if j/block<len(dead)&&dead[j/block]==block {
       if target[j]!=0 {t.Fatal("nonzero shadow hole")}
       if b!=0 {retainedByCRC++}
     } else if target[j]!=b {t.Fatal("copied shadow live/layout bytes changed")}
   }
   touched+=int64(holes*block)
   mustOK(t,os.Remove(f.Name()))
 }
 rep,e:=l.s.agCompact(false);mustOK(t,e)
 var actualAfter int64
 for _,g:=range b9Groups(t,l.dir) {st,e:=os.Stat(g);mustOK(t,e);actualAfter+=st.Sys().(*syscall.Stat_t).Blocks*512}
 for k,want:=range l.want {
   _,got,e:=l.s.GetObject("b",k);if e!=nil||!bytes.Equal(got,want){t.Fatal("stock after real compaction",k,e)}
 }
 t.Logf("LR684 row groups=%d log_alloc_before=%d sealed_alloc_before=%d shadow_alloc_before=%d shadow_alloc_after=%d theoretical_discard=%d overwritten_crc_bytes=%d stock_alloc_after=%d stock_copied=%d",len(x.groups),modelBefore,victimsBefore,shadowBefore,shadowAfter,touched,retainedByCRC,actualAfter,rep.BytesCopied)
}
