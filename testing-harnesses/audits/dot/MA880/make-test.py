from pathlib import Path
s=Path("ma875/src/ma875_test.go").read_text().replace("ma875","ma880").replace("MA875","MA880")
s=s.replace("TestMA880NativeSSTConstructionReusesCheckedMetadata","TestMA880NativeRestartInferFromCheckedBlocks")
s=s.replace("ma880Mode.Store(0)","ma880Mode.Store(false)").replace("ma880Mode.Store(int32(arm))","ma880Mode.Store(arm==1)")
s=s.replace("for j := range 4","for j := range 2").replace("(r + j) % 4","(r + j) % 2")
s=s.replace("ma880TableReuse","ma880Reused").replace("ma880DigestReuse","ma880Detected")
s=s.replace("if table != int64(arm&1) || digest != int64((arm>>1)&1) {","if digest!=int64(arm) || (arm==0 && table!=0) || (arm==1 && table==0) {")
assert "digest!=int64(arm)" in s
Path("ma880/src/ma880_test.go").write_text(s)
