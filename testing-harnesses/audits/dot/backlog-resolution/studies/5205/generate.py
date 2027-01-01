from pathlib import Path
import sys,subprocess
out=Path(sys.argv[1]);subprocess.run(['python','studies/5187/portable_smoke.py','replay5171/zeros3.go',str(out)],check=True);s=out.read_text();i=s.index('func main(){');out.write_text(s[:i]+Path('studies/5205/extension.inc').read_text())
