from pathlib import Path
import sys,subprocess
a,b,c=map(Path,sys.argv[1:])
tmp=b.with_suffix('.3902.in')
subprocess.run([sys.executable,'ma3884/prepare.py',str(a),str(tmp),str(c)],check=True)
s=tmp.read_text().replace('MA3884','MA3902').replace('ma3884','ma3902')
tmp.unlink()
s=s.replace('for _,period:=range []time.Duration{0,time.Millisecond,3*time.Millisecond} {','for _,profile:=range []int{0,1,2} {\n for _,period:=range []time.Duration{time.Millisecond,3*time.Millisecond} {')
s=s.replace('for _, parallel := range []int{1,4} {','for _, parallel := range []int{4} {')
s=s.replace('fmt.Sprintf("pace%d-slots%d-correct%t-round%d-arm%d",period,parallel,correct,j,mode)',
            'fmt.Sprintf("profile%d-pace%d-slots%d-correct%t-round%d-arm%d",profile,period,parallel,correct,j,mode)')
x='ma3830Mode = mode'
assert s.count(x)==1
s=s.replace(x,x+'''
                    remoteReadahead,remoteHedge,remoteAdaptive=profile>=1,profile==2,profile==2
''')
s=s.replace('if bytes != wb || gets != wg {','if profile==0&&(bytes!=wb||gets!=wg) {')
x='r.close()'
assert s.count(x)==1
s=s.replace(x,'''if gets<=0||bytes<=0||bytes>2*sz { t.Fatal("drained wire outside the exact fixture bounds") }
                    '''+x)
s=s.replace('price pace=%d slots=%d','price profile=%d pace=%d slots=%d').replace('gets=%d",period,parallel','gets=%d",profile,period,parallel')
s=s.replace('t.Log("MA3902 exact:', '}\n t.Log("MA3902 exact:')
b.write_text(s)
