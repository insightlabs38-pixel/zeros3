from pathlib import Path
s=Path("ma851/source/zeros3.go").read_text()
a="func startRepStreamSized(src *storeRepSource, produce func(w io.Writer) error, expected int64) *repStreamReader {"
assert s.count(a)==1
s=s.replace(a,'''var ma852Disable atomic.Bool
var ma852Hints atomic.Int64
'''+a+'''
 if ma852Disable.Load(){expected=0}
 if expected>0 {ma852Hints.Add(1)}''',1)
Path("ma852/src/zeros3.go").write_text(s)
