from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1]);subprocess.run([sys.executable,'ma2220/generate.py',str(p)],check=True)
s=p.read_text()
a=s.index('func (s *Store) remoteOffload(');z=s.index('// errOffloadShared defers',a);q=s[a:z]
old='''add:=func(sum [32]byte){
   loc,ok:=st.lookup(sum)
   if !ok||st.packs[loc.pack].tier!=tierCold{return}'''
assert q.count(old)==1
q=q.replace(old,'''addLocation:=func(loc packLoc){
   if st.packs[loc.pack].tier!=tierCold{return}''')
old='''if m!=nil {
   for i:=range m.ends {add([32]byte(m.sums[i*32:i*32+32]))}
  }else{'''
assert q.count(old)==1
q=q.replace(old,'''add:=func(sum [32]byte){
   ma2242Scalar.Add(1)
   if loc,ok:=st.lookup(sum);ok{addLocation(loc)}
  }
  if m!=nil {
   if ma2242Batch.Load()&&len(m.ends)>=8{
    var keys [locBatch][32]byte
    var out [locBatch]*locRec
    for base:=0;base<len(m.ends);base+=locBatch{
     n:=min(locBatch,len(m.ends)-base)
     for i:=range n{keys[i]=[32]byte(m.sums[(base+i)*32:(base+i+1)*32])}
     st.bestMany(keys[:n],out[:n]);ma2242Vector.Add(int64(n))
     for _,r:=range out[:n]{if r!=nil{addLocation(r.loc())}}
    }
   }else{
    for i:=range m.ends{add([32]byte(m.sums[i*32:i*32+32]))}
   }
  }else{''')
p.write_text(s[:a]+'''var ma2242Batch atomic.Bool
var ma2242Scalar,ma2242Vector atomic.Int64

'''+q+s[z:])
