from pathlib import Path
s=Path("ma880/src/ma880_test.go").read_text().replace("ma880","ma885").replace("MA880","MA885")
s=s.replace("TestMA885NativeRestartInferFromCheckedBlocks","TestMA885NativeSSTEarlyAndDelayedRestart")
a=s.index('[]string{"wide_plain"');b=s.index('} {',a)
s=s[:a]+'''[]string{"curl_curl-8_15_0_16384","jq_jq-1.7_16384","nginx_release-1.28.0_16384","dense_early","dense_delayed"'''+s[b:]
needle="want := slices.Clone(p.Digests)"
assert s.count(needle)==1
s=s.replace(needle,'''t.Logf("MA885 interval name=%s restart=%d blocks=%d",name,p.RestartInterval,len(p.Blocks))
 '''+needle,1)
needle='src := l.s.newRepSource(root.Descs, nil)'
assert s.count(needle)==1
s=s.replace(needle,'''if arm==1 {
   if name=="dense_early" && table>4 {t.Fatalf("early control needed %d blocks",table)}
   if name=="dense_delayed" && (table<=4 || table>=int64(len(p.Blocks))) {t.Fatalf("delayed inference not exercised: %d of %d blocks",table,len(p.Blocks))}
  }
  '''+needle,1)
Path("ma885/src/ma885_test.go").write_text(s)
