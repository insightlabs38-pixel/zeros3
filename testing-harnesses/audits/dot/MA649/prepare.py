from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text()
a='root := fmt.Sprint(scope) + "\\x00" + bucket + "\\x00" + key'
assert s.count(a)==1
Path(argv[2]).write_text(s.replace(a,a.replace("fmt.Sprint(scope)","scope.String()")))
