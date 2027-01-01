from pathlib import Path
import sys,subprocess
base=Path(sys.argv[1]).read_text();code=Path('studies/5250/native.inc').read_text();s=base+'\n'+code;Path(sys.argv[2]).write_text(s);r=subprocess.run(['diff','-u','--label','a/zeros3.go',sys.argv[1],'--label','b/zeros3.go',sys.argv[2]],capture_output=True);assert r.returncode==1;Path('studies/5250/native.patch').write_bytes(r.stdout)
