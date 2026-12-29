import pathlib,sys,subprocess,difflib
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text();s=old
start=s.index('func (a *SparseCountArchive) Verify(');body=s[start:];assert body.rstrip().endswith('}')
# The accepted sparse archive is appended at EOF. Reuse its exact verification
# and return only the independently checked norms to the retained source.
sig='func (a *SparseCountArchive) Verify(ctx context.Context, expected *[32]byte) error {'
assert body.startswith(sig)
inner=body.replace(sig,'func (a *SparseCountArchive) verifyNorms(ctx context.Context, expected *[32]byte)(map[uint64]sparseCountNat,error){',1)
# Transform returns only in outer function, not the eachGroup callback.
a=inner.index('for _, f := range a.groups');b=inner.index('if !bytes.Equal',a)
pre=inner[:a].replace('return e','return nil,e').replace('return fmt.Errorf','return nil,fmt.Errorf')
mid=inner[a:b];# outer eachGroup error after callback ends
needle='}); e != nil {\n\t\t\treturn e\n\t\t}'
assert needle in mid
mid=mid.replace(needle,'}); e != nil {\n return nil,e\n }')
post=inner[b:].replace('return fmt.Errorf','return nil,fmt.Errorf')
assert post.rstrip().endswith('return nil\n}')
post=post.rstrip()[:-len('return nil\n}')]+ 'return norm,nil\n}\n'
s=s[:start]+sig+'\n _,e:=a.verifyNorms(ctx,expected);return e\n}\n'+pre+mid+post+'\n'+p.joinpath('query.go.txt').read_text()
s=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s.encode()).decode();p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
