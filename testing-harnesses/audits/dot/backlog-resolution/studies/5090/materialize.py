from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text();i='// TypedRowChange is a row that two generations hold differently.'
assert s.count(i)==1
p.write_text(s.replace(i,Path(__file__).with_name('implementation.go.txt').read_text()+i,1))
