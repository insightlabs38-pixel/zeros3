import pathlib,sys,difflib,subprocess
p=pathlib.Path(__file__).parent
old=pathlib.Path(sys.argv[1]).read_text()
a=old.index('func (w *VolumeWriter) Clone(');b=old.index('\n// Resize changes the size.',a)
f=old[a:b]
needle='''\tif w.tryWholeClone(src, parts) {
\t\treturn nil
\t}'''
assert f.count(needle)==1
f=f.replace(needle,needle+'''
    if used,e:=w.tryRelativeClone(src,parts);used{return e}
''')
s=old[:a]+f+old[b:]+'\n'+p.joinpath('graft.go.txt').read_text()
s=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s.encode()).decode()
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
