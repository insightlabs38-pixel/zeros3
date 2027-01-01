from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text();old='// TypedRowChange is a row that two generations hold differently.'
assert s.count(old)==1
p.write_text(s.replace(old,Path(__file__).with_name('implementation.go.txt').read_text()+old,1))
