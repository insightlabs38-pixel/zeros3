import pathlib,sys,difflib
p=pathlib.Path(sys.argv[1]);old=p.read_text();s=old
needle='remaining,physical,logical int64;hits uint64}'
assert s.count(needle)==1;s=s.replace(needle,'remaining,physical,logical int64;hits uint64;cacheCap int;cache map[uint64]*list.Element;cacheOrder list.List}',1)
needle=' if s.block==id{s.hits++}else{if int64(alloc)>s.remaining{return 0,fmt.Errorf("DuckDB shared metadata: physical budget")};if s.buf==nil'
assert s.count(needle)==1;s=s.replace(needle,' s.allocationLookup(id);if s.block==id{s.hits++}else{if int64(alloc)>s.remaining{return 0,fmt.Errorf("DuckDB shared metadata: physical budget")};s.allocationBuffer();if s.buf==nil',1)
needle='s.block=id}\n if s.logical>'
assert s.count(needle)==1;s=s.replace(needle,'s.block=id;s.allocationStore(id)}\n if s.logical>',1)
s+='\n'+pathlib.Path(__file__).with_name('implementation.go.txt').read_text();pathlib.Path(__file__).with_name('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
if '--extract' in sys.argv:p.write_text(s)
