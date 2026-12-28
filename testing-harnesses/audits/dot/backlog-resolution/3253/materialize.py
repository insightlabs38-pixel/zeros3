import pathlib,difflib,sys,subprocess
p=pathlib.Path(__file__).parent
base=pathlib.Path(sys.argv[1])
old=base.read_text()
s='package main\n'+p.joinpath('projection.go.txt').read_text()+'\n'+p.joinpath('public.go.txt').read_text()
gofmt='/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'
out=subprocess.check_output([gofmt],input=s.encode()).decode().removeprefix('package main\n')
new=old+'\n'+out
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),new.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
