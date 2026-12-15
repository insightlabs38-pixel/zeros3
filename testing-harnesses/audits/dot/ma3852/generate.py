from pathlib import Path
import tempfile,subprocess,sys
a,b=map(Path,sys.argv[1:])
r=Path(__file__).resolve().parents[1]
with tempfile.TemporaryDirectory() as d:
    prior=a
    stages=["ma3788","ma3792","ma3822"]
    for i,stage in enumerate(stages):
        out=b if i==len(stages)-1 else Path(d)/f"{stage}.go"
        subprocess.run([sys.executable,str(r/stage/"generate.py"),str(prior),str(out)],check=True)
        prior=out
