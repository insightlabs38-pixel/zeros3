from pathlib import Path
s=Path("ma871/src/ma871_test.go").read_text().replace("ma871","ma876").replace("MA871","MA876")
s=s.replace("TestMA876NativeSSTPlanResidency","TestMA876NativeSSTSpareOnlyResidency")
s=s.replace('[]string{"solo", "mixed"}','[]string{"solo","mixed","skew","rotate"}')
s=s.replace("for round := range 7","for round := range 9").replace("for step := range 2","for step := range 3").replace("(round + step) % 2","(round + step) % 3")
s=s.replace("ma876Enabled.Store(arm == 1)","ma876Mode.Store(int32(arm))").replace("ma876Enabled.Store(false)","ma876Mode.Store(0)")
needle="read(key, i)"
assert s.count(needle)==1
s=s.replace(needle, """if lane=="skew" && i%4==3 {key=names[(i/4+round)%len(names)]}
 if lane=="rotate" && i>=32 {key=names[0]}
 read(key, i)""",1)
s=s.replace("(arm == 0 && plans != 0)","(arm == 0 && plans != 0) || (arm==2 && plan>int64(capMiB)<<18)")
assert "ma876Enabled" not in s and '"rotate"' in s
Path("ma876/src/ma876_test.go").write_text(s)
