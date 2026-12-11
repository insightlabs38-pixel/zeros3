from pathlib import Path
p=Path(__file__).resolve().parent
d=p.parent/'lr496/src'
s=(d/'zeros3.go').read_text()
assert s.count('var lr496Grouped atomic.Int64')==1
(p/'src/zeros3.go').write_text(s.replace('lr496Grouped','lr497Grouped'))
t=(d/'lr496_heat_transfer_test.go').read_text().replace('lr496','lr497').replace('LR496','LR497')
t=t.replace('"io"','"io"\n "maps"')
a=t.index('type group struct {')
b=t.index('for _, mixed :=',a)
t=t[:a]+t[b:]
a=t.index('pick := func(scores')
b=t.rindex('\n\t\t\t}\n\t\t})')
assert a<b
t=t[:a]+'''
                    scores256 := projected(256)
                    scores4096 := projected(4096)
                    facts:=func(rs []lr497Read)map[string]int64{
                        out:=map[string]int64{}
                        for _,r:=range rs{out[r.pack]+=r.stored}
                        return out
                    }
                    stableFact,shiftedFact,uniformFact:=facts(stable),facts(changed),facts(uniform)
                    for _,pack:=range slices.Sorted(maps.Keys(now)){
                        t.Logf("LR497 facts mixed=%t cold=%t pack=%s cost=%d old=%d digest256=%d digest4096=%d stable=%d shifted=%d uniform=%d",
                             mixed,cold,pack,now[pack],prev[pack],scores256[pack],scores4096[pack],stableFact[pack],shiftedFact[pack],uniformFact[pack])
                    }
'''+t[b:]
(p/'src/lr497_heat_transfer_test.go').write_text(t)
t=(d/'lr496_corpus_test.go').read_text().replace('lr496','lr497').replace('LR496','LR497')
(p/'src/lr497_corpus_test.go').write_text(t)
