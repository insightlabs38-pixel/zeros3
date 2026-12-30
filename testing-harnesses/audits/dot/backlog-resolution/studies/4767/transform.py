import pathlib,sys,difflib
p=pathlib.Path(sys.argv[1]);old=p.read_text();s=old
needle='physical,output int64;free map[uint64]bool}'
assert s.count(needle)==1;s=s.replace(needle,'physical,output int64;free map[uint64]bool;cacheCap int;cache map[uint64]*list.Element;cacheOrder list.List}',1)
needle=' if s.block!=id{if int64(alloc)>s.remainingPhysical{return fmt.Errorf("DuckDB segment reader: physical budget")};if s.buf==nil'
assert s.count(needle)==1;s=s.replace(needle,' if s.cacheLookup(id){return nil};if s.block!=id{if int64(alloc)>s.remainingPhysical{return fmt.Errorf("DuckDB segment reader: physical budget")};s.cacheBuffer();if s.buf==nil',1)
needle='s.block=id}\n return nil\n}'
assert s.count(needle)==1;s=s.replace(needle,'s.block=id;s.cacheStore(id)}\n return nil\n}',1)
s+='\n'+pathlib.Path(__file__).with_name('implementation.go.txt').read_text();pathlib.Path(__file__).with_name('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
if '--extract' in sys.argv:p.write_text(s)
