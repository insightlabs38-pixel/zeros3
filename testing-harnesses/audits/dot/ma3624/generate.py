from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
p='// skipRef skips a dictionary reference or an inline string.'
assert s.count(p)==1
b.write_text(s.replace(p,Path(__file__).with_name('helpers.inc').read_text()+'\n'+p,1))
