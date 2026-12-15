from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
c=b.with_suffix('.3950.in')
subprocess.run([sys.executable,'ma3918/prepare.py',str(a),str(c)],check=True)
s=c.read_text().replace('MA3918','MA3950').replace('ma3918Mode','ma3950Mode')
c.unlink()
s=s.replace('range []int{1,8,32}','range []int{1}')
s=s.replace('for _,baseBudget:=range []int64{80<<10,88<<10,112<<10,152<<10}{','for _,headroom:=range []int64{16<<10,24<<10,32<<10,48<<10,1<<20}{\n baseBudget:=int64(152<<10)')
s=s.replace('"scale%d-fixture-%d-budget-%d-arm-%d",scale,fixture,budget,arm','"fixture-%d-room-%d-arm-%d",fixture,headroom,arm')
x='rep, e := s.maintainOnline(context.Background(), opt)'
assert s.count(x)==1
s=s.replace(x,'''s.space.mu.Lock()
          oldFloor,oldStat:=s.space.floor,s.space.statfs
          liveDir:=tierPackDir(s.root,tierHot)
          const testFloor=int64(8<<20)
          s.space.floor=testFloor
          s.space.statfs=func(p string)(int64,int64,error){
              if p==liveDir{return testFloor/4+headroom,1<<30,nil}
              return statfsSpace(p)
          }
          s.space.mu.Unlock()
          rep, e := s.maintainOnline(context.Background(), opt)
          s.space.mu.Lock()
          s.space.floor,s.space.statfs=oldFloor,oldStat
          s.space.mu.Unlock()''')
s=s.replace('fixture=%d budget=%d arm=%d source=', 'fixture=%d budget=%d arm=%d room=%d deferred=%d actualsrc=%d source=')
s=s.replace('scale,fixture,budget,arm,source','scale,fixture,budget,arm,headroom,rep.SpaceDeferred,rep.RewriteSourceBytes,source')
x='t.Logf("MA3950 exact: fixture %d budget %d both reopened survivor sets",fixture,budget)'
assert s.count(x)==1
s=s.replace(x,'t.Logf("MA3950 exact: fixture %d room %d both reopened survivor sets; bounded minus stock pack bytes %d",fixture,headroom,pair[1].after-pair[0].after)')
b.write_text(s)
