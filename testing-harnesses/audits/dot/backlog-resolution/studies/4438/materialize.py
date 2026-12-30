import pathlib,sys,difflib
p=pathlib.Path(sys.argv[1]);old=p.read_text();s=old
a='type JPEG2000PacketDirectory struct{ view *JPEG2000PhysicalView; packets []JPEG2000PacketSpan }';b='type JPEG2000PacketDirectory struct{ view *JPEG2000PhysicalView; part int; packets []JPEG2000PacketSpan }';assert s.count(a)==1;s=s.replace(a,b)
a='out:=&JPEG2000PacketDirectory{view:v};seq:=0';b='out:=&JPEG2000PacketDirectory{view:v,part:part};seq:=0';assert s.count(a)==1;s=s.replace(a,b)
s+='\n'+pathlib.Path(__file__).with_name('implementation.go.txt').read_text().strip()+'\n'
pathlib.Path(__file__).with_name('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
