from pathlib import Path
s=Path("ma888/src/zeros3.go").read_text()
assert s.count("var ma888Enabled atomic.Bool")==1
Path("ma891/src/zeros3.go").write_text(s.replace("ma888","ma891"))
