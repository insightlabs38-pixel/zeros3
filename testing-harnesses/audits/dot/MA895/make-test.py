from pathlib import Path
s=Path("ma893/src/ma893_native_test.go").read_text().replace("ma893","ma895").replace("MA893","MA895")
s=s.replace("TestMA895NativeSSTPredictedEarlyAbort","TestMA895NativeSSTPredictorGate")
a=s.index('[]string{"wide_snappy"');b=s.index('} {',a)
s=s[:a]+'''[]string{"wide_snappy","curl_curl-8_15_0_4096","jq_jq-1.7_16384","nginx_release-1.28.0_16384","dense_early","dense_delayed","curl_curl-8_17_0_16384","jq_jq-1.8.1_4096","nginx_release-1.29.4_4096"'''+s[b:]
s=s.replace("for r := range 9","for r := range 7").replace("for j := range 4","for j := range 3").replace("(r + j) % 4","(r + j) % 3")
s=s.replace("ma895Mode.Store(int32(arm))","ma895Mode.Store([3]int32{0,3,4}[arm])")
i=s.index("if (table > 0)");j=s.index("src := l.s.newRepSource",i)
s=s[:i]+'''active:=ma895ActiveBlocks.Load()-active0
 if (arm==0 && (active!=0||table!=0||digest!=0)) || (arm==1 && snappy>0 && active==0) || (snappy==0 && active!=0) {t.Fatal("wrong gate coverage")}
 '''+s[j:]
s=s.replace("ot, od := ma895GoEarly.Load(), ma895CPPEarly.Load()","ot, od := ma895GoEarly.Load(), ma895CPPEarly.Load()\n active0:=ma895ActiveBlocks.Load()")
s=s.replace("want := slices.Clone(p.Digests)", """snappy:=0
    for _,bl:=range p.Blocks{if bl.Trailer[0]==repSSCompSnappy{snappy++}}
    want := slices.Clone(p.Digests)""",1)
s=s.replace("table=%d digest=%d\",","table=%d digest=%d gate=%d\",").replace("table, digest)","table,digest,active)")
assert "active0" in s and '"dense_early"' in s and 'gate=%d' in s
Path("ma895/src/ma895_test.go").write_text(s)
