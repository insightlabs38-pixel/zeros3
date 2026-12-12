from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1])
subprocess.run([sys.executable,str(Path(__file__).resolve().parent.parent/'ma2342'/'generate.py'),str(p)],check=True)
s=p.read_text()
a=s.index('var ma2338Direct atomic.Uint32')
b=s.index('func buildRemoteReadIndexPlanned(',a)
z=s.index('// parseRemoteReadIndex validates',b)
chosen=s[b:z].replace('buildRemoteReadIndexPlanned(', 'buildRemoteReadIndex(', 1)
assert 'ma2338' not in chosen and 'func buildRemoteReadIndex(' in chosen
p.write_text(s[:a]+chosen+s[z:])
