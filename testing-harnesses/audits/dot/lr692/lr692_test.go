//go:build linux

package main

import (
 "bytes"
 "crypto/sha256"
 "fmt"
 "os"
 "path/filepath"
 "slices"
 "syscall"
 "testing"
)

func lr692Alloc(t *testing.T,l *authLab) int64 {
 var n int64
 for _,path:=range b9Groups(t,l.dir) {
    st,e:=os.Stat(path);mustOK(t,e)
    n+=st.Sys().(*syscall.Stat_t).Blocks*512
 }
 return n
}
func TestLR692IdleReclaimMarginalControls(t *testing.T){
 defer lr692Mode.Store(0)
 defer lr692Measuring.Store(false)
 paths,e:=filepath.Glob(filepath.Join(os.Getenv("LR631_CORPUS"),"curl-*.tar.gz"))
 if e!=nil||len(paths)!=4 {t.Fatal("pinned sources",e)}
 source:=lr651Tar(t,paths[1])
 var names []string
 for k,v:=range source {if len(v)>=16<<10{names=append(names,k)}};slices.Sort(names)
 b9Grouped(t,1<<20)
 for _,cohort:=range []struct{floor,live int}{{10<<10,3},{12<<10,4},{20<<10,4},{56<<10,3}} {
  floor,live:=cohort.floor,cohort.live
  for mode:=range 4 {
   t.Run(fmt.Sprintf("%d-%d-%d",floor,live,mode),func(t *testing.T){
    lr692Mode.Store(int32(mode))
    l:=newAuthLab(t)
    var records []*authRecord
    for j,k:=range names[:live] {
       body:=source[k][:16<<10]
       l.put(fmt.Sprint(j),body)
       r:=&authRecord{SHA:sha256.Sum256(body),Size:int64(len(body)),Form:authFormPin}
       for i:=0;i<len(body);i+=256 {
          v:=body[i:i+256]
          h,e:=l.s.casWrite(v);mustOK(t,e);r.Pieces=append(r.Pieces,authPiece{h,int64(len(v))})
       }
       records=append(records,r)
    }
    for cycle:=range 6 {
     for _,r:=range records {r.Gen++;mustOK(t,l.s.authPublish(r))}
     for rounds:=0;rounds<2000;rounds++ {
       x:=&l.s.auth.ag
       if x.groups[x.last].end>=int64(floor){break}
       r:=records[rounds%len(records)];r.Gen++;mustOK(t,l.s.authPublish(r))
       if rounds==1999{t.Fatal("active threshold not reached")}
     }
     l.close();l.open()
     mustOK(t,l.s.agRefresh())
     before:=lr692Alloc(t,l)
     at:=l.s.auth.ag.groups[l.s.auth.ag.last].end
     lr692Write.Store(0);lr692Measuring.Store(true)
     rep,e:=l.s.agCompact(false)
     lr692Measuring.Store(false);mustOK(t,e)
     after:=lr692Alloc(t,l)
     l.close();l.open()
     for k,want:=range l.want {
       _,got,e:=l.s.GetObject("b",k)
       if e!=nil||!bytes.Equal(want,got){t.Fatal("exact object after explicit maintenance",k,e)}
     }
     t.Logf("LR692 row target=%d live_keys=%d mode=%d cycle=%d act=%d alloc_before=%d alloc_after=%d bytes_written=%d copied=%d groups_reclaimed=%d",floor,live,mode,cycle,at,before,after,lr692Write.Load(),rep.BytesCopied,rep.Compacted)
    }
   })
  }
 }
}
