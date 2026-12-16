from pathlib import Path
import sys
stock,code,out=map(Path,sys.argv[1:])
s=stock.read_text()
i=s.index("# Reuse a successful compiler phase")
assert s.count("run_executable_phase()") == 1
out.write_text(s[:i]+code.read_text())
