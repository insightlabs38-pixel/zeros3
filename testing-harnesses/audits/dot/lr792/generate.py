from pathlib import Path
import sys
p=Path(sys.argv[1])
s=['package main\nimport("bytes";"encoding/binary";"slices")\n']
for width in [4,6,8,10,12]:
 n=1<<width; shift=16-width
 s.append('''
func widthBITS(ds []bundleChunkDesc) ([]bundleChunkDesc,error) {
 var end,next [BINS]int
 key:=func(x bundleChunkDesc)int{return int(binary.BigEndian.Uint16(x.sha[:2])>>SHIFT)}
 for _,d:=range ds{end[key(d)]++}
 var n int
 for i,c:=range end{
  if c>len(ds)*3/4{return planBundleChunks(ds)}
  next[i]=n;n+=c;end[i]=n
 }
 start:=0
 for k,stop:=range end {
  for i:=next[k];i<stop;{
   dest:=key(ds[i])
   if dest==k{i++;next[k]=i;continue}
   at:=next[dest];ds[at],ds[i]=ds[i],ds[at];next[dest]++
  }
  slices.SortFunc(ds[start:stop],func(a,b bundleChunkDesc)int{return bytes.Compare(a.sha[:],b.sha[:])})
  start=stop
 }
 return finishCandidate(ds)
}
'''.replace('BITS',str(width)).replace('BINS',str(n)).replace('SHIFT',str(shift)))
p.write_text('\n'.join(s))
