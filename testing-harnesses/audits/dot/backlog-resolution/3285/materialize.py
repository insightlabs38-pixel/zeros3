import pathlib,difflib,sys,subprocess
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text();s=old
a='''\t\tvar run []side
\t\tlo, hi := size, int64(0)'''
b='''\t\tvar run []side'''
assert s.count(a)==1;s=s.replace(a,b)
a='''\t\t\trun, lo, hi = append(run, x), min(lo, off), max(hi, off+n)
\t\t}
\t\tvar old []byte
\t\tif len(run) > 0 && run[0].index {
\t\t\tif hi-lo > pqFooterMax {
\t\t\t\treturn refuse("offset indexes spread over %d bytes", hi-lo)
\t\t\t}
\t\t\tif old, err = read(lo, hi-lo); err != nil {
\t\t\t\treturn nil, 0, err
\t\t\t}
\t\t}
\t\tfor _, x := range run {'''
b='''\t\t\trun = append(run, x)
\t\t}
        // Offset indexes may be close together or spread across a very large
        // valid file. Bound each read window, not the distance between all
        // selected indexes. Preserve composer order and original offset values.
        var old []byte
        var lo,hi int64
\t\tfor i, x := range run {'''
assert s.count(a)==1;s=s.replace(a,b)
a='''\t\t\tir := &tcReader{b: old[off-lo:][:n]}'''
b='''            if old==nil||off<lo||off+n>hi{
                if n>pqFooterMax{return refuse("one offset index of %d bytes",n)}
                lo,hi=off,off+n
                for _,next:=range run[i+1:]{
                    at,_:=tcGet[int64](next.f,next.off);length,_:=tcGet[int64](next.f,next.len)
                    // Do not read long gaps; small adjacent metadata gaps
                    // amortize remote request overhead with bounded inflation.
                    if at<lo||at>hi&&at-hi>4096||at+length-lo>pqFooterMax{break}
                    hi=max(hi,at+length)
                }
                old=nil
                if old,err=read(lo,hi-lo);err!=nil{return nil,0,err}
                if int64(len(old))!=hi-lo{return damaged()}
            }
\t\t\tir := &tcReader{b: old[off-lo:][:n]}'''
assert s.count(a)==1;s=s.replace(a,b)
gofmt='/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt';s=subprocess.check_output([gofmt],input=s.encode()).decode()
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
