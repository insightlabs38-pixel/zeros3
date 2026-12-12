from pathlib import Path
import runpy,sys
p=Path(sys.argv[1])
runpy.run_path("ma2028/generate.py")
s=p.read_text()
s=s.replace("c.ma2028Touch(f)","if ma2028Indexed.Load() { c.ma2028Touch(f) }")
p.write_text(s)
