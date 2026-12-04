from pathlib import Path
p=Path("zeros3.go");s=p.read_text()
old='if hi|lo == 0xff || hi > 15 || lo > 15 {'
assert s.count(old)==1
p.write_text(s.replace(old,'if hi|lo > 15 {'))
