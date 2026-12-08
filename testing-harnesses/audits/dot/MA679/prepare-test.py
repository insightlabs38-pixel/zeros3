from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text().replace('MA677','MA679')
s=s.replace('"bytes"','"bytes"\n"maps"')
a='seed := df24Graph(t, l.s, p0)'
assert s.count(a)==1
s=s.replace(a,'''native := rgProducerSums
 stock,e:=os.ReadFile(os.Getenv("MA679_STOCK"));mustOK(t,e)
 legacy,_,e:=df45ProducerSums(stock);mustOK(t,e)
 if !rgSourceVerified(){t.Fatal("unmodified native guard required")}
 defer func(){rgProducerSums=native}()
 rgProducerSums=maps.Clone(legacy)
 df45SetExe(t,0)
 '''+a)
a='''\tpoolRead676 = os.Getenv("MA679_MODE") == "pooled"
\tpoolPlan670 = poolRead676
\tdefer func() { poolRead676 = false; poolPlan670 = false }()
\tfirst := df24Graph(t, l.s, p0)'''
assert s.count(a)==1
s=s.replace(a,'''prior:=df24Graph(t,l.s,p0)
 if prior.pc.st.Written!=0||prior.pc.st.OptionHits==0||df24Sig(prior)!=want{t.Fatal("existing exact plan cache did not warm")}
 rgProducerSums=native
 df45SetExe(t,1)
 var m0,m1 runtime.MemStats
 runtime.ReadMemStats(&m0);start:=time.Now()
 upgrade:=df24Graph(t,l.s,p0)
 upgradeNs:=time.Since(start).Nanoseconds();runtime.ReadMemStats(&m1)
 if upgrade.pc.st.OptionMisses==0||upgrade.pc.st.Written==0||df24Sig(upgrade)!=want{t.Fatal("invalid native upgrade receipt")}
 t.Logf("MA679 migrate old_h=%d misses=%d rebuilt=%d bytes=%d alloc=%d ns=%d exact=true",prior.pc.st.OptionHits,upgrade.pc.st.OptionMisses,upgrade.pc.st.Written,upgrade.pc.st.WrittenBytes,m1.TotalAlloc-m0.TotalAlloc,upgradeNs)
 first:=df24Graph(t,l.s,p0)''')
Path(argv[2]).write_text(s)
