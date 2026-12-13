from pathlib import Path
import sys
p,q=map(Path,sys.argv[1:])
s=p.read_text().replace('745','746').replace('ReleaseBlindExtentCeiling','DigestLayoutSnapshotGuard')
def repl(a,b):
 global s
 assert s.count(a)==1,(a[:60],s.count(a))
 s=s.replace(a,b,1)
repl(' "syscall"',' "syscall"\n "time"')
repl('    for _,data:=range []map[string][]byte{old,current}{', '''    snapshot:=newUUIDv7()
    for step,data:=range []map[string][]byte{old,current}{''')
repl('    }\n    for k:=range old{', '''     if step==0{
      rows,e:=s.captureSnapshotEntries("b","");mustOK(t,e)
      if len(rows)!=len(old){t.Fatal("snapshot has wrong row count")}
      mustOK(t,s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion:snapshotFormatVersion,SnapshotID:snapshot,
       CreatedAt:time.Now().UTC(),SourceBucket:"b",Entries:rows}))
     }
    }
    for k:=range old{''')
repl('opt.TargetBytes,opt.MinBytes,opt.Compress=512<<10,1,compress','opt.TargetBytes,opt.MinBytes,opt.Compress,opt.Layout=512<<10,1,compress,layoutDigest')
repl('    for _,keep:=range []int{1,0}{','''    keep:=0
    for _,pinned:=range []bool{true,false}{
     if !pinned{mustOK(t,s.deleteSnapshot(snapshot))}''')
repl('     if keep==0{','''     if pinned&&dead!=0{t.Fatal("snapshot did not keep every old record")}
     if !pinned{''')
repl('compress=%t keep=%d','compress=%t snapshot-pinned=%t')
repl('lane.family,compress,keep,partialPacks','lane.family,compress,pinned,partialPacks')
q.write_text(s)
