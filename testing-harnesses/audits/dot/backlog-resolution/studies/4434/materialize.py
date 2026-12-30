import pathlib,sys,difflib
p=pathlib.Path(sys.argv[1]);old=p.read_text();ns={};exec(pathlib.Path(__file__).with_name('transform.py').read_text(),ns);s=ns['transform'](old)+'\n'+pathlib.Path(__file__).with_name('implementation.go.txt').read_text().strip()+'\n'
pathlib.Path(__file__).with_name('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
