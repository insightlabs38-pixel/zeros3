from pathlib import Path
s=Path("ma891/src/zeros3.go").read_text()
assert s.count("var ma891Enabled atomic.Bool")==1
Path("ma894/src/zeros3.go").write_text(s.replace("ma891","ma894"))
