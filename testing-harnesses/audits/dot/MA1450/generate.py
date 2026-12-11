from pathlib import Path
p=Path(__file__).resolve().parent
t=(p.parent/'recovery-df7172/src/zeros3.go').read_text()
names=['nativeDictSample','legacyNativeDict']
for n in names:
 x=t.index('func '+n+'(')
 y=t.index('\n}',x)+2
 f=t[x:y]
 ext=f.replace(n,n+'Measured',1)
 a=ext.index(') []')
 ext=ext[:a]+', perf *ma1450Memo, reuse bool'+ext[a:]
 start='probe := newPackCompressor()'
 assert ext.count(start)==1
 ext=ext.replace(start,'''var probe *packCompressor
 if reuse && perf.writer!=nil {probe=perf.writer}else{probe=newPackCompressor()}
 if reuse {perf.writer=probe}''')
 a='''if _, codec := probe.encodeIndependent(data[:min(len(data), 8<<10)]);'''
 assert ext.count(a)==1
 if n=='legacyNativeDict':
  ext=ext.replace(a,'''perf.legacy++
        if _,codec:=probe.encodeIndependent(data[:min(len(data),8<<10)]);''')
  old='''codec == packCodecDeflate {
			recs = append(recs, data)
		}'''
  assert ext.count(old)==1
  ext=ext.replace(old,'''codec==packCodecDeflate{
            perf.mark(batch[i*len(batch)/k].sum,true)
            recs=append(recs,data)
        }else{perf.mark(batch[i*len(batch)/k].sum,false)}''')
 else:
  ext=ext.replace(a,'''if !perf.compressible(probe,batch[i*len(batch)/k].sum,data)''')
  ext=ext.replace('if !perf.compressible(probe,batch[i*len(batch)/k].sum,data) codec != packCodecDeflate {','if !perf.compressible(probe,batch[i*len(batch)/k].sum,data){')
 t=t[:y]+'\n\n'+ext+t[y:]
a='''cands := []*packDict{nil, newNativeDict(legacyNativeDict(batch, read), batch)}'''
assert t.count(a)==1
t=t.replace(a,'''perf:= &ma1450Memo{}
 if ma1450ProbeArm==2 {perf.m=make(map[[32]byte]bool,2*packDictRecords)}
 legacy:=legacyNativeDictMeasured(batch,read,perf,ma1450ProbeArm!=0)
 cands:=[]*packDict{nil,newNativeDict(legacy,batch)}''')
a='''full := coverPackDict(nativeDictSample(batch, read, sample), top)'''
assert t.count(a)==1
t=t.replace(a,'''full:=coverPackDict(nativeDictSampleMeasured(batch,read,sample,perf,ma1450ProbeArm!=0),top)
 if ma1450ProbeStats!=nil{ma1450ProbeStats(perf)}''')
inject='''
// Test-only counters and switches. Under all arms, both sampler paths
// read from the same verified source and still handle read errors separately.
var ma1450ProbeArm int
var ma1450ProbeStats func(*ma1450Memo)
type ma1450Memo struct {
 writer *packCompressor
 m map[[32]byte]bool
 legacy,cover,reused int
}
func(m *ma1450Memo)mark(h [32]byte,ok bool){if m.m!=nil{m.m[h]=ok}}
func(m *ma1450Memo)compressible(w *packCompressor,h [32]byte,b []byte) bool {
 if ok,hit:=m.m[h];hit{m.reused++;return ok}
 m.cover++
 _,codec:=w.encodeIndependent(b[:min(len(b),8<<10)])
 return codec==packCodecDeflate
}

'''
t=t.replace('func nativeDictSample(',inject+'func nativeDictSample(',1)
(p/'src/zeros3.go').write_text(t)
h=(p.parent/'ma1446/src/ma1446_corpus_test.go').read_text().replace('1446','1450')
(p/'src/ma1450_corpus_test.go').write_text(h)
s=(p.parent/'ma1446/src/ma1446_test.go').read_text().replace('1446','1450')
s=s.replace('defer func() { ma1450CoverObserver = nil }()','defer func() { ma1450ProbeStats = nil; ma1450ProbeArm=0 }()')
a=s.index('\n\t\t\t\t\ttrainBytes, dictCap, calls')
b=s.index('\n\t\t\t\t\tvar pre',a)
s=s[:a]+'''
                    calls,lc,cc,rr:=0,0,0,0
                    ma1450ProbeArm=arm
                    ma1450ProbeStats=func(m *ma1450Memo){calls++;lc=m.legacy;cc=m.cover;rr=m.reused}
'''+s[b:]
a=s.index('\n\t\t\t\t\tif calls != 1')
s=s[:a]+'''
                    if calls!=1||lc==0{t.Fatal("did not exercise both compression probes")}
                    if arm<2&&rr!=0||arm==2&&rr==0 {t.Fatal("probe control incorrect",arm,lc,cc,rr)}
                    t.Logf("MA1450 cohort=%s pair=%d arm=%d legacy=%d cover=%d reused=%d pack=%d ns=%d alloc=%d id=%x",name,p,arm,lc,cc,rr,len(content),elapsed.Nanoseconds(),post.TotalAlloc-pre.TotalAlloc,id[:8])
                }
            }
        })
    }
}
'''
s=s.replace('\n\t"fmt"','')
(p/'src/ma1450_test.go').write_text(s)
