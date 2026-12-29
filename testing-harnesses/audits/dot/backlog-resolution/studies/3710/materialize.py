import pathlib,sys,difflib
p=pathlib.Path(__file__).parent;s=pathlib.Path(sys.argv[1]).read_text();needle='tbl := newDigestTable(mans.len())';assert s.count(needle)==1
t=s.replace(needle,'tbl := newDigestTable(chooseReachHint3710(mans.len()))',1)
p.joinpath('instrument.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),t.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
