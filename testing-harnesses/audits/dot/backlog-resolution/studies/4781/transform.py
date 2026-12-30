import pathlib,sys,difflib
p=pathlib.Path(sys.argv[1]);old=p.read_text();s=old
needle='Entries []DuckDBCatalogEntry; Complete bool;'
assert s.count(needle)==1;s=s.replace(needle,'Entries []DuckDBCatalogEntry; SimpleIndexes []DuckDBSimpleIndexDefinition; Complete bool;',1)
needle='func ReadDuckDBCatalogPrefix(ctx context.Context,src io.ReaderAt,d *DuckDBPlainDirectory,maxPhysical,maxMetadata int64,maxSlots,maxItems int)(*DuckDBCatalogPrefix,error){'
assert s.count(needle)==1;s=s.replace(needle,needle+'return readDuckDBCatalogWithIndexMode(ctx,src,d,maxPhysical,maxMetadata,maxSlots,maxItems,false)}\nfunc ReadDuckDBCatalogWithSimpleIndexes(ctx context.Context,src io.ReaderAt,d *DuckDBPlainDirectory,maxPhysical,maxMetadata int64,maxSlots,maxItems int)(*DuckDBCatalogPrefix,error){return readDuckDBCatalogWithIndexMode(ctx,src,d,maxPhysical,maxMetadata,maxSlots,maxItems,true)}\nfunc readDuckDBCatalogWithIndexMode(ctx context.Context,src io.ReaderAt,d *DuckDBPlainDirectory,maxPhysical,maxMetadata int64,maxSlots,maxItems int,includeIndexes bool)(*DuckDBCatalogPrefix,error){',1)
needle='if kind!=1&&kind!=2{a.UnsupportedKind=kind;'
assert s.count(needle)==1;s=s.replace(needle,'if kind==4&&includeIndexes{x:=r.simpleIndex();if r.err==nil{a.SimpleIndexes=append(a.SimpleIndexes,x)};continue};if kind!=1&&kind!=2{a.UnsupportedKind=kind;',1)
needle='a.Complete=len(a.Entries)==n';assert s.count(needle)==1;s=s.replace(needle,'a.Complete=len(a.Entries)+len(a.SimpleIndexes)==n',1)
s+='\n'+pathlib.Path(__file__).with_name('implementation.go.txt').read_text();pathlib.Path(__file__).with_name('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
if '--extract' in sys.argv:p.write_text(s)
