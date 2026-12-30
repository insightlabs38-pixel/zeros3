import pathlib,sys,difflib
p=pathlib.Path(sys.argv[1]);old=p.read_text()
assert old.count('func(v *FASTQRecordFileView) ReadRecord(')==1 or old.count('func (v *FASTQRecordFileView) ReadRecord(')==1
s=old+'\n'+pathlib.Path(__file__).with_name('implementation.go.txt').read_text().strip()+'\n'
pathlib.Path(__file__).with_name(sys.argv[2] if len(sys.argv)>2 else 'native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
