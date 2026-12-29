import pathlib,sys,subprocess,difflib,re
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text()
s,n=re.subn(r'rootRuns, bitmapRuns\s+\[\]FATRun','rootRuns, bitmapRuns, upcaseRuns []FATRun',old,count=1);assert n==1
needle='if bc != (int64(bl)+v.cluster-1)/v.cluster'
assert s.count(needle)==1
s=s.replace(needle,'v.upcaseRuns = ur\n\t'+needle,1)+'\n'+p.joinpath('projection.go.txt').read_text()
s=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s.encode()).decode();p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
