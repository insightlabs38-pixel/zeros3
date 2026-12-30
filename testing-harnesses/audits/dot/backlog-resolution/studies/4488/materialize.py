import pathlib,sys,difflib
p=pathlib.Path(sys.argv[1]);old=p.read_text();s=old
if '\n\t"compress/zlib"\n' not in s:
 assert s.count('\n\t"compress/gzip"\n')==1;s=s.replace('\n\t"compress/gzip"\n','\n\t"compress/gzip"\n\t"compress/zlib"\n')
s+='\n'+pathlib.Path(__file__).with_name('implementation.go.txt').read_text().strip()+'\n'
pathlib.Path(__file__).with_name('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
