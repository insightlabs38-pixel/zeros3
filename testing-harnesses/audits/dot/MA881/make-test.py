from pathlib import Path
s=Path("ma875/src/ma875_test.go").read_text().replace("ma875","ma881").replace("MA875","MA881")
s=s.replace("TestMA881NativeSSTConstructionReusesCheckedMetadata","TestMA881NativeSSTFramingWithoutKeyCopies")
s=s.replace("ma881TableReuse","ma881Keyless").replace("ma881DigestReuse","ma881Sharedless")
s=s.replace("if table != int64(arm&1) || digest != int64((arm>>1)&1) {","if (table>0)!=(arm&1!=0) || (digest>0)!=(arm&2!=0) || (arm==3 && table!=digest) {")
assert "table>0" in s
Path("ma881/src/ma881_test.go").write_text(s)
