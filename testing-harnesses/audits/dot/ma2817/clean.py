from pathlib import Path
import sys
src,dst=sys.argv[1:]
s=Path(src).read_text()
o='var ma2813ReuseExpected = os.Getenv("MA2813_MODE")=="expected"\n'
assert s.count(o)==1 and s.count('ma2813ReuseExpected && bodySHA!=nil')==1
s=s.replace(o,'').replace('ma2813ReuseExpected && bodySHA!=nil','bodySHA!=nil && len(entries)>=4096')
assert "ma2813" not in s
Path(dst).write_text(s)
