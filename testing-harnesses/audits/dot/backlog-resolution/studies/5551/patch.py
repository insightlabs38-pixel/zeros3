from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('// Narrow guarded star grouping:')
p.write_text(s[:a]+Path(__file__).with_name('extension.go.txt').read_text())
