import pathlib,sys,difflib
p=pathlib.Path(sys.argv[1]);old=p.read_text();s=old
def rep(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b,1)
rep('narrow bool // request-scoped explicit plaintext extents','narrow bool // request-scoped explicit plaintext extents\n\tforceNarrow bool // explicit typed source policy; never inherited by ordinary codec views')
rep('pw.narrow = buckets && b-a <= 64<<10','pw.narrow = pw.forceNarrow || buckets && b-a <= 64<<10')
rep('func (v *ExactGzipSourceView) readAtTrace(p []byte, off int64, tr *repCodecTrace) (int, error) {',
'''func (v *ExactGzipSourceView) readAtTrace(p []byte, off int64, tr *repCodecTrace) (int, error) {
\treturn v.readAtTracePolicy(p, off, tr, len(p)<=4096)
}

func (v *ExactGzipSourceView) readAtTracePolicy(p []byte, off int64, tr *repCodecTrace, forceNarrow bool) (int, error) {''')
rep('pw := &repPlainWin{body: exactGzipRangeSource{v.source}, size: v.recipe.Source.Size, tr: tr}', 'pw := &repPlainWin{body: exactGzipRangeSource{v.source}, size: v.recipe.Source.Size, tr: tr, forceNarrow: forceNarrow}')
pathlib.Path(__file__).with_name('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
