import pathlib,sys,difflib
p=pathlib.Path(sys.argv[1]);old=p.read_text();s=old
pairs=[
('if p.Order!=0||pageGroups<=0||maxPages<=0','if pageGroups<=0||maxPages<=0'),
('d.widthBase=align(int64(p.Groups)*int64(p.RefBits));','d.refBase=int64((p.Order+1)*p.Extra)*8;d.widthBase=align(d.refBase+int64(p.Groups)*int64(p.RefBits));'),
('if len(serialized)<124||(len(serialized)-124)%32!=0','if p.Order!=0||len(serialized)<124||(len(serialized)-124)%32!=0')]
for a,b in pairs:
 assert s.count(a)==1,a;s=s.replace(a,b)
s+='\n'+pathlib.Path(__file__).with_name('implementation.go.txt').read_text().strip()+'\n'
pathlib.Path(__file__).with_name('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
