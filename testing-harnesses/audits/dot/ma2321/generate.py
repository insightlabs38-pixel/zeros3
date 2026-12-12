from pathlib import Path
import sys, subprocess
p=Path(sys.argv[1])
subprocess.run([sys.executable,str(Path(__file__).resolve().parent.parent/'ma2318'/'generate.py'),str(p)],check=True)
s=p.read_text()
needle='spanBudget=256<<10'
assert s.count(needle)==1
s=s.replace(needle,'spanBudget=ma2321Reservation.Load()')
p.write_text(s.replace('var ma2318Enabled atomic.Bool','var ma2318Enabled atomic.Bool\nvar ma2321Reservation atomic.Int64'))
