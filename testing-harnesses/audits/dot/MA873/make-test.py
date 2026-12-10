from pathlib import Path
s=Path("ma868/src/ma868_test.go").read_text().replace("ma868","ma873").replace("MA868","MA873")
s=s.replace("TestMA873NativeWideSSTPreparedRangeCost","TestMA873NativeSSTHeadHoldout")
i=s.index('[]string{"pebble-v7",');j=s.index('} {',i)
s=s[:i]+'''[]string{"curl_curl-8_15_0_4096","curl_curl-8_15_0_16384","jq_jq-1.7_4096","jq_jq-1.7_16384","nginx_release-1.28.0_4096","nginx_release-1.28.0_16384"'''+s[j:]
s=s.replace("for j := range 4","for j := range 2").replace("(r + j) % 4","(r + j) % 2")
s=s.replace("src.close()", """var base repSSRangeStats
   lo:=int64(len(b)/3)
   for arm:=range 2 {
    ma873Mode.Store(int32(arm))
    got,st,e:=repSCReadSSTRange(c,lo,4096)
    mustOK(t,e)
    if !bytes.Equal(got,b[lo:lo+4096]) || (arm==1 && st!=base) {t.Fatal("typed head changed native fetched component stats")}
    base=st
   }
   ma873Mode.Store(0)
   src.close()""",1)
Path("ma873/src/ma873_test.go").write_text(s)
