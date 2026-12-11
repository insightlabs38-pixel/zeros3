from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'recovery-df7172/src/zeros3.go').read_text()
anchor='func (m *manifestReader) fetchRun(i int) {\n\tdata, errs := m.pr.read(m.sums, m.locs)'
assert s.count(anchor)==1
s=s.replace(anchor,'''var lr496Grouped atomic.Int64

'''+anchor+'''
    // Audit-only observation of successful records in physical packed runs.
    if trace:=m.s.packTrace;trace!=nil&&trace.OnRecord!=nil {
        for k,l:=range m.locs{
            if errs[k]!=nil{continue}
            lr496Grouped.Add(1)
            trace.OnRecord(&m.sums[k],l.pack,int64(l.off),l.stored,l.logical,l.codec,0,0)
        }
    }
''',1)
(p/'src/zeros3.go').write_text(s)
tests=(p.parent/'lr495/src/lr495_heat_transfer_test.go').read_text().replace('lr495','lr496').replace('LR495','LR496')
def swap(a,b):
 global tests
 assert tests.count(a)==1,(tests.count(a),a)
 tests=tests.replace(a,b,1)
swap('hotStart int, seed uint64)', 'hotStart int, seed uint64, cold bool)')
swap('defer s.Close()\n\tst := s.packSnap()', '''defer s.Close()
 if cold{s.ccache=newChunkCache(0)}
 lr496Grouped.Store(0)
 st:=s.packSnap()''')
swap('return reads, st','''var seen int64
 for _,r:= range reads{seen+=r.stored}
 t.Logf("LR496 capture cold=%t hot=%d seed=%d signed_requests=1440 packed_callbacks=%d grouped_callbacks=%d wrapper_bytes=%d",cold,hotStart,seed,len(reads),lr496Grouped.Load(),seen)
 return reads,st''')
swap('train, old := lr496Trace(t, f, 7, 160)', '''trainWarm,old:=lr496Trace(t,f,7,160,false)
 trainCold,_:=lr496Trace(t,f,7,160,true)''')
a='''			stable, _ := lr496Trace(t, f, 7, 240)
			changed, _ := lr496Trace(t, f, len(f.data)/2, 360)
			uniform, _ := lr496Trace(t, f, -1, 480)
'''
swap(a,'')
swap('counts := map[[32]byte]int64{}', '''for _,cold:=range []bool{false,true}{
 train:=trainWarm
 if cold{train=trainCold}
 stable,_:=lr496Trace(t,f,7,240,cold)
 changed,_:=lr496Trace(t,f,len(f.data)/2,360,cold)
 uniform,_:=lr496Trace(t,f,-1,480,cold)
 counts := map[[32]byte]int64{}''')
swap('LR496 mixed=%t cohort=','LR496 mixed=%t cold=%t cohort=')
swap('mixed, hold.label, lane.label,','mixed,cold,hold.label,lane.label,')
a=tests.rfind('\n\t\t})')
assert a>0
tests=tests[:a]+'\n }'+tests[a:]
(p/'src/lr496_heat_transfer_test.go').write_text(tests)
t=(p.parent/'lr495/src/lr495_corpus_test.go').read_text().replace('lr495','lr496').replace('LR495','LR496')
(p/'src/lr496_corpus_test.go').write_text(t)
