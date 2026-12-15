from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
tmp=b.with_suffix('.3918.in')
subprocess.run([sys.executable,'ma3908/prepare.py',str(a),str(tmp)],check=True)
s=tmp.read_text().replace('MA3908','MA3918').replace('ma3908Mode','ma3918Mode')
tmp.unlink()
s=s.replace('"testing"','"testing"\n "syscall"\n "time"')
s=s.replace('type outcome struct{ source,stage,net,after int64 }','type outcome struct{ source,stage,net,after int64 }\n for _,scale:=range []int{1,8,32}{')
s=s.replace('for _,budget:=range []int64{80<<10,88<<10,112<<10,152<<10}{','for _,baseBudget:=range []int64{80<<10,88<<10,112<<10,152<<10}{\n budget:=baseBudget*int64(scale)')
s=s.replace('fmt.Sprintf("fixture-%d-budget-%d-arm-%d", fixture,budget,arm)','fmt.Sprintf("scale%d-fixture-%d-budget-%d-arm-%d",scale,fixture,budget,arm)')
x='b4Body(i*25+j+fixture*256, 8<<10)'
assert s.count(x)==1
s=s.replace(x,'b4Body(i*25+j+fixture*256,(8<<10)*scale)')
x='TargetBytes: 1 << 20, MinBytes: 1'
assert s.count(x)==1
s=s.replace(x,'TargetBytes:(1<<20)*int64(scale),MinBytes:1')
s=s.replace('opt.Compress=false','opt.Compress=false\n           opt.TargetBytes=(1<<20)*int64(scale)')
x='chosen:=selectMaintRewriteBytes(slices.Clone(cand),budget,&pre)'
assert s.count(x)==1
s=s.replace(x,'''var timing []int64
           for k:=range 7{
             var m MaintReport
             p:=slices.Clone(cand)
             start:=time.Now()
             selectMaintRewriteBytes(p,budget,&m)
             if k>0{timing=append(timing,time.Since(start).Nanoseconds())}
           }
           slices.Sort(timing)
           '''+x)
x='var after int64\n            for i,p:=range snap.packs{if !snap.isGone(uint32(i)){after+=p.size}}'
assert s.count(x)==1
s=s.replace(x,'''var after int64
            var blocks int64
            for i,p:=range snap.packs{
              if snap.isGone(uint32(i)){continue}
              after+=p.size
              var fs syscall.Stat_t
              mustOK(t,syscall.Stat(p.path,&fs));blocks+=fs.Blocks
            }''')
s=s.replace('MA3918 price fixture=%d','MA3918 price scale=%d fixture=%d').replace('physical-write=%d",fixture,budget,arm,source,stage,net,oldBytes,after,rep.BytesWritten)','physical-write=%d blocks=%d selector-median-ns=%d",scale,fixture,budget,arm,source,stage,net,oldBytes,after,rep.BytesWritten,blocks,timing[len(timing)/2])')
s=s.rstrip()+'\n}\n'
# Candidate count grows with physical packing. Wide cases must take the stock fallback.
s=s.replace('len(cand) > 16','len(cand) > 64').replace('6..16 actual candidates','6..64 actual candidates')
s=s.replace('net,after int64','net,after,blocks,n int64')
s=s.replace('source,stage,net,after}', 'source,stage,net,after,blocks,int64(len(cand))}')
s=s.replace('if pair[1].stage>', 'if pair[0].n > 12 && pair[0] != pair[1] { t.Fatalf("wide fallback changed selection or footprint: %+v", pair) }; if pair[1].stage>')
assert 'pair[0].n > 12' in s and 'blocks,int64(len(cand))}' in s
b.write_text(s)
