from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1028/src/ma1028_test.go').read_text().replace('MA1028','MA1030').replace('ma1028','ma1030')
o='''{"jq", "jq-1.7.tar.gz", "jq-1.8.1.tar.gz"},
		{"nginx", "release-1.26.3.tar.gz", "release-1.29.4.tar.gz"},'''
n='''{"jq-older", "jq-1.6.tar.gz", "jq-1.7.tar.gz"},
  {"nginx-adjacent", "release-1.26.3.tar.gz", "release-1.28.0.tar.gz"},
  {"curl-adjacent", "curl-8_15_0.tar.gz", "curl-8_17_0.tar.gz"},'''
assert s.count(o)==1
s=s.replace(o,n).replace('[]int{0, 2, 5, -1, 0}','[]int{0, 2, -1, 0}')
old='q, selected, spent = ma1030Mix(t, q, raw, budget)'
new='''started:=time.Now()
 q, selected, spent = ma1030Mix(t,q,raw,budget)
 t.Logf("MA1030 selection=%s round=%d arm=%d ns=%d",f.family,round,arm,time.Since(started).Nanoseconds())'''
assert s.count(old)==1
(p/'src'/'ma1030_test.go').write_text(s.replace(old,new))
