from pathlib import Path
import difflib,subprocess
d=Path(__file__).parent;s=Path('/tmp/zs-resume/studies/1999/final/zeros3.go').read_text();o=s
a='l.Key.Configuration.Separator != "/" ||';assert o.count(a)==1;o=o.replace(a,'(l.Key.Configuration.Separator != "/" && l.Key.Configuration.Separator != ".") ||',1)
a='if e = visit(path.Join(prefix, "c"), "c", 0); e != nil {\n\t\treturn res, e\n\t}';assert o.count(a)==1;o=o.replace(a,(d/'dot-core.txt').read_text(),1)
# Restrict dirname adjustment to this function's operation loop.
a='dir := path.Dir(p.target)\n\t\t\tif !made[dir] {';assert o.count(a)==1;o=o.replace(a,'dir := path.Dir(p.target)\n\t\t\tif dir!="."&&!made[dir] {',1)
o=subprocess.run(['gofmt'],input=o,text=True,capture_output=True,check=True).stdout
(d/'native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),o.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
