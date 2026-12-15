from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
p='// runVersions implements '
assert s.count(p)==1
helper=Path(__file__).with_name('helpers.inc').read_text()
b.write_text(s.replace(p,helper+'\n'+p,1))
