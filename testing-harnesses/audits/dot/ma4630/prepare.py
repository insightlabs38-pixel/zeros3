from pathlib import Path
import sys
src,dst=map(Path,sys.argv[1:])
s=src.read_text().replace('4616','4630').replace('Ext4SurvivorGeometry','Ext4BoundedReplacement')
a='''   x,y:=0,0'''
assert s.count(a)==1 and s.endswith('}\n')
s=s[:s.index(a)]+r'''
   eligible:=[]int{}
   before:=0
   for i,p:=range packs{if n:=verify(p,live);n>0{eligible=append(eligible,i);old+=p.physical;before+=n}}
   if before!=len(live){t.Fatal("source coverage",before,len(live))}
   if len(eligible)==0 || len(selected)!=len(live){t.Fatal("empty/equal survivor fixture", len(eligible),len(selected))}
   for _,width:=range []int{1,2,4,8,16}{
    var initial,used,peak,logical,final int64
    active:=map[int]packedGroup4630{}
    for _,i:=range eligible{
     active[i]=makePack(records[i*group:(i+1)*group])
     initial+=active[i].physical
    }
    if initial!=old{t.Fatal("mismatched start",initial,old)}
    used,peak=initial,initial
    checked,outputs:=0,0
    for at:=0;at<len(eligible);at+=width{
     batch:=eligible[at:min(at+width,len(eligible))]
     want:=map[[32]byte][]byte{}
     var subset []manifestGeometry4630
     for _,i:=range batch{
      p:=active[i]
      for _,r:=range records[i*group:(i+1)*group]{if _,yes:=live[r.sha];yes{want[r.sha]=r.bytes;subset=append(subset,r)}}
      must(syncDir(filepath.Dir(p.path)))
     }
     readback:=0
     for i:=0;i<len(subset);i+=group{
      q:=makePack(subset[i:min(i+group,len(subset))])
      used+=q.physical
      final+=q.physical
      logical+=q.size
      disk,e:=os.Open(q.path);must(e)
      parsed,_,e:=readPackLayout(disk,q.size);must(e);must(disk.Close())
      if len(parsed)!=len(q.entries){t.Fatal("packed index row count")}
      q.entries=parsed
      readback+=verify(q,want)
      must(syncDir(filepath.Dir(q.path)))
      outputs++
     }
     if readback!=len(want){t.Fatal("output coverage",readback,len(want))}
     peak=max(peak,used)
     for _,i:=range batch{
      p:=active[i];must(os.Remove(p.path));must(syncDir(filepath.Dir(p.path)))
      used-=p.physical
     }
     checked+=readback
    }
    if checked!=len(live)||used!=final{t.Fatal("final accounting",checked,len(live),used,final)}
    t.Logf("MA4630 shape=%s width=%d live=%d loose=%d initial=%d peak=%d extra=%d final=%d logical_write=%d outputs=%d",
      shape.name,width,len(live),loose,initial,peak,peak-initial,final,logical,outputs)
   }
  })
 }
}
'''
s=s.replace('var loose,old,new,rewritten int64','var loose,old int64')
dst.write_text(s)
