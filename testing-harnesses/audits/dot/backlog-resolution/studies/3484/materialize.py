import pathlib,sys,subprocess,difflib,re
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text()
s=old.replace('type VerityView struct {','type VerityView struct {\n cacheMu sync.Mutex\n cache map[int64]verityCachedBlock\n cacheBytes int\n dataBlocks,hashBlocks,cacheHits atomic.Int64',1)
assert s!=old
needle='v.dataOwner, v.treeOwner = d, h'
assert s.count(needle)==1;s=s.replace(needle,needle+'\n if h!=nil{v.cache=map[int64]verityCachedBlock{}}',1)
i=s.index('func (v *VerityView) verifyBlock(');j=s.index('\nfunc (v *VerityView) ReadAt(',i)
s=s[:i]+p.joinpath('cache.go.txt').read_text()+s[j:]
s=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s.encode()).decode();p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
