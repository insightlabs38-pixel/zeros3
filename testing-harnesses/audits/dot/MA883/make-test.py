from pathlib import Path
s=Path("ma876/src/ma876_test.go").read_text().replace("ma876","ma883").replace("MA876","MA883")
s=s.replace("TestMA883NativeSSTSpareOnlyResidency","TestMA883NativeSSTStreakResidency")
s=s.replace('[]string{"solo", "mixed", "skew", "rotate"}','[]string{"solo","mixed","skew","rotate","burst"}')
s=s.replace("for step := range 3","for step := range 4").replace("(round + step) % 3","(round + step) % 4")
s=s.replace("read(key, i)","if lane==\"burst\" {key=names[(i/4+round)%len(names)]}\n read(key,i)",1)
s=s.replace("cpu, wall := ma883CPU(), time.Now()","cpu, wall := ma883CPU(), time.Now()\n priorSwaps:=ma883Swaps.Load()")
s=s.replace("(arm == 2 && plan > int64(capMiB)<<18)","(arm >= 2 && plan > int64(capMiB)<<18)")
s=s.replace("plans=%d\",","plans=%d swaps=%d\",").replace("objects, roots, plans)","objects, roots, plans,ma883Swaps.Load()-priorSwaps)")
assert '"burst"' in s and 'swaps=%d' in s
Path("ma883/src/ma883_test.go").write_text(s)
