from pathlib import Path
s=Path("ma894/src/ma894_test.go").read_text().replace("ma894","ma896").replace("MA894","MA896")
s=s.replace("TestMA896DF64FixedOfferSSTPeerLatency","TestMA896DF64DemandAdmission")
s=s.replace("[]int{8, 16, 96}","[]int{8,16}").replace("for r := range 7","for r := range 6").replace("for j := range 2 {","for j := range 3 {").replace("(r + j) % 2","(r + j) % 3")
s=s.replace("ma896Enabled.Store(arm == 1)","ma896Mode.Store(int32(arm))").replace("ma896Enabled.Store(false)","ma896Mode.Store(0)")
s=s.replace("(arm == 1 && ma896Hits.Load()","(arm != 0 && ma896Hits.Load()")
assert "ma896Enabled" not in s and "(r + j) % 3" in s and "for r := range 6" in s
s=s.replace("71121","81121").replace("91240","99340").replace("(3*i+r)%no","(5*i+2*r+1)%no")
Path("ma896/src/ma896_test.go").write_text(s)
