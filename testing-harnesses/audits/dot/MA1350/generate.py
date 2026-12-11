from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
t=(q/'ma1346/src/ma1346_primary_price_linux_test.go').read_text()
t=t.replace('"fmt"','"fmt"\n"runtime"\n"time"')
t=t.replace('TestMA1346PrimaryCompressionPrice','TestMA1350PrimaryProbeScale').replace('MA1346 lane=','MA1350 lane=')
a='for _, lane := range []string{"text-duplicate", "random-control", "text-primary"} {'
assert t.count(a)==1
t=t.replace(a,'''for _, arm:=range []struct{lane string; dup int}{{"text-duplicate",51},{"text-duplicate",123},{"text-duplicate",205},{"text-duplicate",356},{"random-control",205},{"text-primary",205}} {
    lane:=arm.lane''')
t=t.replace('for trial := range 8 {','for trial := range 4 {').replace('fmt.Sprintf("%s-%02d", lane, trial)','fmt.Sprintf("%s-%d-%02d",lane,arm.dup,trial)')
t=t.replace('for i := range 20 {','for i := range arm.dup {').replace('for i := range 80 {','for i := range 1024-arm.dup {')
t=t.replace('seed := trial*120 + i','seed := trial*2048 + i').replace('seed := trial*120 + 21 + i','seed := trial*2048 + arm.dup + i')
a='frac, e := r.saving(u, rawPassSampleBytes)\n\t\t\t\tmustOK(t, e)'
assert t.count(a)==1
t=t.replace(a,a+'''
                alt:=newRawSampler(st,live,0)
                corrected,e:=alt.ma1347PrimarySaving(u,rawPassSampleBytes)
                mustOK(t,e);alt.close()
                for pair:=range 5{
                 for slot:=range 2{
                  mode:=(pair+slot)%2
                  sampler:=newRawSampler(st,live,0)
                  runtime.GC();var a,b runtime.MemStats
                  runtime.ReadMemStats(&a);start:=time.Now()
                  var out float64;var e error
                  if mode==0{out,e=sampler.saving(u,rawPassSampleBytes)}else{out,e=sampler.ma1347PrimarySaving(u,rawPassSampleBytes)}
                  elapsed:=time.Since(start);runtime.ReadMemStats(&b)
                  mustOK(t,e);sampler.close()
                  if mode==0&&out!=frac||mode==1&&out!=corrected{t.Fatal("repeat estimate changed")}
                  t.Logf("MA1350-timing lane=%s dup=%d trial=%d pair=%d mode=%d alloc=%d ns=%d",lane,arm.dup,trial,pair,mode,b.TotalAlloc-a.TotalAlloc,elapsed.Nanoseconds())
                 }
                }
''')
a='float64(truth) >= thresh)'
assert a in t
t=t.replace(a,'float64(truth)>=thresh,u.gainOf(corrected),float64(u.gainOf(corrected))>=thresh,arm.dup)')
t=t.replace('all_primary=%t"','all_primary=%t corrected=%d new_prediction=%t dup=%d"')
(p/'src/ma1350_primary_price_linux_test.go').write_text(t)
