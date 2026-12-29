import pathlib,sys,subprocess,difflib
p=pathlib.Path(__file__).parent
old=pathlib.Path(sys.argv[1]).read_text()
a=old.index('func (s *Store) VolumeOpenNAR(')
b=old.index('\nfunc (v *NARView) Close()',a)
f=old[a:b]
assert f.count('OpenNAR(r, r.Size(), offset, length)')==1
f=f.replace('OpenNAR(r, r.Size(), offset, length)','openNARVolumeMetadata(r, r.Size(), offset, length)')
s=old[:a]+f+old[b:]+'\n'+p.joinpath('window.go.txt').read_text()
s=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s.encode()).decode()
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
