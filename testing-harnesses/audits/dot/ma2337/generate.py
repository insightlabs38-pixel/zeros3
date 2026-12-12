from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1])
subprocess.run([sys.executable,str(Path(__file__).resolve().parent.parent/'ma2334'/'generate.py'),str(p)],check=True)
s=p.read_text()
old='if decodedBudget>=2<<20 && slices.Contains(format.Features,remotePackFeature){'
assert s.count(old)==1
s=s.replace(old,'if ma2337Enable.Load() && decodedBudget>=2<<20 && slices.Contains(format.Features,remotePackFeature){')
old='func openStoreLocked('
assert s.count(old)==1
p.write_text(s.replace(old,'var ma2337Enable atomic.Bool\n\n'+old))
