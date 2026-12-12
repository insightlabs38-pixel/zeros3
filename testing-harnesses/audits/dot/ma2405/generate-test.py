from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text().replace('MA2404','MA2405')
a=s.index('func TestMA2405ExactSnapshotLayout')
b=s.index('func TestMA2405OptimizeRecordMatches',a)
s=s[:a]+s[b:]
s=s.replace(' "slices"\n','')
old=''' for _,n:=range []int{6,24}{t.Run(fmt.Sprint(n),func(t *testing.T){
    l:=newAuthLab(t)'''
assert s.count(old)==1
s=s.replace(old,''' defer func(){ma2405Mode=0}()
 for _,n:=range []int{6,24}{for _,mode:=range []int{0,1,2,3}{
 t.Run(fmt.Sprintf("%d/%d",n,mode),func(t *testing.T){
    ma2405Mode=mode
    ma2405Copies,ma2405Slots=0,0
    l:=newAuthLab(t)''')
old='''    t.Logf("MA2405 histories=%d nodes=%d partitions=%d sha=%s",n,rep.Nodes,rep.Partitions,want)
 })}
}'''
assert s.count(old)==1
s=s.replace(old,'''    if ma2405Copies==0 || ma2405Slots==0 {t.Fatal("snapshot counters not reached")}
    t.Logf("MA2405 histories=%d mode=%d nodes=%d partitions=%d copies=%d slots=%d sha=%s",n,mode,rep.Nodes,rep.Partitions,ma2405Copies,ma2405Slots,want)
 })}}
}''')
Path(sys.argv[2]).write_text(s)
