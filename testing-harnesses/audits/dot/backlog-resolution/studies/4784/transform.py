import pathlib,sys,difflib
p=pathlib.Path(sys.argv[1]);old=p.read_text();s=old
start=s.index('width:=uint64(0);switch t.ID{');end=s.index('\n  co:=',start);s=s[:start]+'width:=duckDBLegacyScalarWidth(t)'+s[end:]
needle='case 1:if t.ID!=53||ceil(n,64)>limit/8{return bad()};end=ceil(n,64)*8'
assert s.count(needle)==1;s=s.replace(needle,'case 1:if t.ID==53{if ceil(n,64)>limit/8{return bad()};end=ceil(n,64)*8}else{w:=duckDBLegacyScalarWidth(t);if w==0||n>limit/w{return bad()};end=n*w}\n case 13:if t.ID!=53{return bad()};var ok bool;end,ok=duckDBLegacyRoaringExtent(p,n);if !ok{return bad()}',1)
s+='\n'+pathlib.Path(__file__).with_name('implementation.go.txt').read_text();pathlib.Path(__file__).with_name('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
if '--extract' in sys.argv:p.write_text(s)
