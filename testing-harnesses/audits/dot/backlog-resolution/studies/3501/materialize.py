import pathlib,sys,subprocess,difflib
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text()
i=old.index('func (s *Store) VolumeBuildVerity(');j=old.index('// OpenVerityView',i)
stock=old[i:j].replace('VolumeBuildVerity(', 'volumeBuildVerityStock3481(',1)
p.joinpath('stock_oracle_test.go').write_text('package main\nimport("cmp";"context";"encoding/hex";"io";"strings")\n'+stock)
s=old.replace('type VerityBuildResult struct {','type VerityBuildResult struct {\n DataReadBytes, ZeroDigestBytes int64',1)
i=s.index('// Aligned bounded source batches; every data block enters exactly once.')
j=s.index('\n\tfor i := range levels {',i)
s=s[:i]+'''res.DataReadBytes,res.ZeroDigestBytes,e=verityNativeSparseLeaves(ctx,r,o.Offset,g,salt,push)
 if e!=nil{return res,e};res.HashedBytes=g.size
'''+s[j:]
s+='\n'+p.joinpath('sparse.go.txt').read_text();s=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s.encode()).decode();p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
