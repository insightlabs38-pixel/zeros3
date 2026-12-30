import pathlib,sys,difflib
p=pathlib.Path(sys.argv[1]);old=p.read_text();s=old
a=' PostgresScalarInlineBytes\n)';b=' PostgresScalarInlineBytes\n PostgresScalarInlineBytes8 // varlena with nominal 8-byte alignment, e.g. float8[]\n)'
assert s.count(a)==1;s=s.replace(a,b)
a='k>PostgresScalarInlineBytes';assert s.count(a)==1;s=s.replace(a,'k>PostgresScalarInlineBytes8')
a='}else{at=(at+3)&^3;if at>len(p)-4';b='}else{align:=4;if k==PostgresScalarInlineBytes8{align=8};at=(at+align-1)&^(align-1);if at>len(p)-4'
assert s.count(a)==1;s=s.replace(a,b);pathlib.Path(__file__).with_name('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
