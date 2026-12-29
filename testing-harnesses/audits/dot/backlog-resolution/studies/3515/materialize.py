import pathlib,sys,subprocess,difflib
p=pathlib.Path(__file__).parent
if p.joinpath("superseded").exists():raise SystemExit(75)
old=pathlib.Path(sys.argv[1]).read_text();s=old
needle='case 5:\n\t\tout, err = squashLZ4(b, max)'
assert needle in s;s=s.replace(needle,'case 4:\n\t\tout, err = squashXZ(b, max)\n\t'+needle,1)
needle='v.codec != 1 && v.codec != 5 && v.codec != 6';assert needle in s;s=s.replace(needle,'v.codec != 1 && v.codec != 4 && v.codec != 5 && v.codec != 6',1)
s+='\n'+p.joinpath('xz.go.txt').read_text();s=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s.encode()).decode();p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
