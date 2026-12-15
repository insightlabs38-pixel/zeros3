from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
c=b.with_suffix('.3964.in')
subprocess.run([sys.executable,'ma3950/prepare.py',str(a),str(c)],check=True)
s=c.read_text().replace('MA3950','MA3964').replace('ma3950Mode','ma3964Mode')
c.unlink()
assert s.count('var pair [2]outcome')==1
s=s.replace('var pair [2]outcome','var pair [3]outcome').replace('for arm:=range 2','for arm:=range 3')
x='t.Logf("MA3964 exact: fixture %d room %d both reopened survivor sets; bounded minus stock pack bytes %d",fixture,headroom,pair[1].after-pair[0].after)'
assert s.count(x)==1
s=s.replace(x,'''if pair[2].after>pair[0].after||pair[2].blocks>pair[0].blocks{t.Fatal("guarded candidate lost physical reclaim")}
        if headroom==1<<20 && pair[2].after!=pair[1].after {t.Fatal("abundant-space guard lost candidate behavior")}
        t.Logf("MA3964 exact: fixture %d room %d reopened; unguarded delta %d guarded delta %d",fixture,headroom,pair[1].after-pair[0].after,pair[2].after-pair[0].after)''')
b.write_text(s)
