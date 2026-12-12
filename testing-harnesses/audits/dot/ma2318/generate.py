from pathlib import Path
import subprocess
import sys
p=Path(sys.argv[1])
subprocess.run([sys.executable,str(Path(__file__).resolve().parent.parent/'ma2317'/'generate.py'),str(p)],check=True)
s=p.read_text()
needle='if decodedBudget>=2<<20 && slices.Contains(format.Features,remotePackFeature){'
assert s.count(needle)==1
s=s.replace(needle,'if ma2318Enabled.Load() && decodedBudget>=2<<20 && slices.Contains(format.Features,remotePackFeature){')
needle='func openStoreLocked('
assert s.count(needle)==1
p.write_text(s.replace(needle,'var ma2318Enabled atomic.Bool\n\n'+needle))
