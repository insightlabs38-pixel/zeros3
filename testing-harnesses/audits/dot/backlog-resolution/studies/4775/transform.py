import pathlib,sys,difflib
p=pathlib.Path(sys.argv[1]);old=p.read_text();s=old
needle='TotalRows,NextRowID uint64}'
assert s.count(needle)==1;s=s.replace(needle,'TotalRows,NextRowID uint64;Indexes []DuckDBARTStorage}',1)
needle='if r.opt(104){for i,n:=0,r.count();i<n&&r.err==nil;i++{r.index()}}'
assert s.count(needle)==1;s=s.replace(needle,'if r.opt(104){for i,n:=0,r.count();i<n&&r.err==nil;i++{e.Indexes=append(e.Indexes,r.artIndex())}}',1)
for method in ('ul','allocator','value','index'):
 prefix='func (r *duckDBCatalogReader) '+method+'(';start=s.index(prefix);end=s.index('\n',start);s=s[:start]+s[end+1:]
s+='\n'+pathlib.Path(__file__).with_name('implementation.go.txt').read_text();pathlib.Path(__file__).with_name('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
if '--extract' in sys.argv:p.write_text(s)
