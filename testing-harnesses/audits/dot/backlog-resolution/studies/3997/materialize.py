import pathlib,sys
b=pathlib.Path(sys.argv[1]);s=b.read_text();needle='// ---- protocol buffers -------------------------------------------------------'
assert s.count(needle)==1
p=pathlib.Path(__file__).with_name('implementation.go.txt')
b.write_text(s.replace(needle,p.read_text()+needle,1))
