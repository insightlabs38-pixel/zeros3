from pathlib import Path
import sys,subprocess
src=Path(sys.argv[1]); dest=Path(sys.argv[2])
subprocess.run([sys.executable,str(Path(__file__).resolve().parent.parent/'ma2330'/'generate-test.py'),str(src),str(dest)],check=True)
s=dest.read_text().replace('MA2330SignedSidecarLayouts','MA2333SignedRemoteBlockTables').replace('MA2330 row','MA2333 row')
s=s.replace('"compress/gzip"','"compress/gzip"\n"encoding/binary"')
s=s.replace('defer ma2328Layout.Store(0)','defer ma2333Cutover.Store(0)')
s=s.replace('ma2328Layout.Store(uint32(mode))','ma2333Cutover.Store([]int32{0,4,0,8}[mode])')
s=s.replace('ma2330LayoutCheck(t,mode)','ma2330LayoutCheck(t,0)')
s+=r'''
var ma2333Sink int

func TestMA2333SmallBlockTableAllocations(t *testing.T) {
 for _,blocks:=range []int{1,2,4,8,12}{
  const log=12
  logical:=uint32(blocks<<log)
  tbl:=make([]byte,packBlockHeader+blocks*packBlockEntry)
  tbl[0],tbl[1]=log,packCoderLZRC
  binary.LittleEndian.PutUint16(tbl[2:4],uint16(blocks))
  for i:=range blocks{
   e:=tbl[packBlockHeader+i*packBlockEntry:]
   binary.LittleEndian.PutUint32(e,uint32(packBlockRaw|(1<<log)))
   e[4]=byte(i+1)
  }
  n:=len(tbl)+int(logical)
  for _,lim:=range []int{0,4,8}{
   allocs:=testing.AllocsPerRun(1024,func(){
    var scratch ma2333BlockScratch
    v,e:=parsePackBlocksScratch(packCodecNative,tbl,n,logical,&scratch,lim)
    if e!=nil||len(v.offs)!=blocks||len(v.sums)!=blocks||v.offs[blocks-1]!=n-(1<<log)||v.sums[blocks-1][0]!=byte(blocks){
     t.Fatal("validated table changed",blocks,lim,v,e)
    }
    ma2333Sink^=v.offs[blocks-1]
   })
   t.Logf("MA2333 parser blocks=%d limit=%d allocs=%.2f",blocks,lim,allocs)
  }
 }
}
'''
dest.write_text(s)
