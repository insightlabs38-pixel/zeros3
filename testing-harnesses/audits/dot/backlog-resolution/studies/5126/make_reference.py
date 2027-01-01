from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a='// saveReadTab keeps the entries this pass used and those it added, within rgReadTabMax.'
assert s.count(a)==1
s=s.replace(a,'''// Test-only R retention experiment; neither alters modeled costs nor keys.
var auditRMode5126 int
var auditRReceipt5126 func(rows,used,kept,raw int)
// saveReadTab keeps the entries this pass used and those it added, within rgReadTabMax.''')
a='keys = keys[:min(len(keys), rgReadTabMax)]\n\tvar w rgPW'
assert s.count(a)==1
s=s.replace(a,'''keys = keys[:min(len(keys), rgReadTabMax)]
    active:=0
    for _,k:=range keys {if t.used[k]{active++}}
    if auditRMode5126==1 {keys=keys[:active]}
    if auditRMode5126==2 {keys=keys[:min(len(keys),active*2)]}
    var w rgPW''')
a="g.pc.put('R', t.k, w.b)"
assert s.count(a)==1
s=s.replace(a,"if auditRReceipt5126!=nil {auditRReceipt5126(len(t.m),len(t.used),len(keys),len(w.b))}\n\t"+a)
Path(sys.argv[2]).write_text(s)
