import pathlib,sys,subprocess,difflib
p=pathlib.Path(sys.argv[1]);old=p.read_text()
needle='// ---- protocol buffers -------------------------------------------------------'
assert old.count(needle)==1
body=pathlib.Path(__file__).with_name('implementation.go.txt').read_text()
part=subprocess.check_output(['gofmt'],input=('package main\n'+body).encode()).decode().split('package main\n',1)[1].strip('\n')+'\n\n'
s=old.replace(needle,part+needle,1)
pathlib.Path(__file__).with_name('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
