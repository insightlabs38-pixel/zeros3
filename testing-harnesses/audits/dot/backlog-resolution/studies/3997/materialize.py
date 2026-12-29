import pathlib,sys,subprocess
b=pathlib.Path(sys.argv[1]);s=b.read_text();needle='// ---- protocol buffers -------------------------------------------------------'
assert s.count(needle)==1
p=pathlib.Path(__file__).with_name('implementation.go.txt')
body=subprocess.check_output(['gofmt'],input=('package main\n'+p.read_text()).encode()).decode().split('package main\n',1)[1].strip('\n')+'\n\n'
b.write_text(s.replace(needle,body+needle,1))
