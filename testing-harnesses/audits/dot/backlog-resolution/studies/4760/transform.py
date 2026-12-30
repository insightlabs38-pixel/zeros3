import pathlib,sys,difflib
p=pathlib.Path(sys.argv[1]);old=p.read_text();s=old
needle='itemsLeft int}'
assert s.count(needle)==1;s=s.replace(needle,'itemsLeft int; virtualConstant *DuckDBVirtualConstant}',1)
needle='r.field(104);r.baseStats(t,0);if r.opt(105)'
assert s.count(needle)==1;s=s.replace(needle,'r.field(104);if s.Codec==2&&r.virtualConstant!=nil{v:=r.virtualConstantStats(t);r.virtualConstant.HasValue=v.HasValue;r.virtualConstant.HasNull=v.HasNull;r.virtualConstant.Raw=v.Raw;r.virtualConstant.Width=v.Width}else{r.baseStats(t,0)};if r.opt(105)',1)
s+='\n'+pathlib.Path(__file__).with_name('implementation.go.txt').read_text();pathlib.Path(__file__).with_name('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
if '--extract' in sys.argv:p.write_text(s)
