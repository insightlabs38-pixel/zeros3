import pathlib,sys,difflib
p=pathlib.Path(sys.argv[1]);old=p.read_text();s=old
def rep(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b,1)
rep('''\tsplit, e := fastqFrame(ctx, 1, raw, [][]byte{cols.meta, cols.headers, cols.seq, cols.qual}, l)
\tif e == nil && (plainErr != nil || len(split) < len(plain)) {
\t\treturn split, nil
\t}
\tif ctx.Err() != nil {
\t\treturn nil, ctx.Err()
\t}
\treturn plain, plainErr''','''\tsplit, e := fastqFrame(ctx, 1, raw, [][]byte{cols.meta, cols.headers, cols.seq, cols.qual}, l)
\tbest, bestErr := plain, plainErr
\tif e == nil && (bestErr != nil || len(split) < len(best)) {
\t\tbest, bestErr = split, nil
\t}
\t// Actual short-read panels did not justify a third compression pass.
\t// Apply the measured pair candidate to long-record blocks only; the
\t// threshold is policy, not a decoder or format limitation.
\trecords, _ := binary.Uvarint(cols.meta)
\tif records > 0 && uint64(len(raw))/records >= 1024 {
\t\tif streams, ok := fastqPairStreams(cols, l); ok {
\t\t\tif pair, pe := fastqFrame(ctx, 2, raw, streams, l); pe == nil && (bestErr != nil || len(pair) < len(best)) {
\t\t\t\tbest, bestErr = pair, nil
\t\t\t}
\t\t}
\t}
\tif ctx.Err() != nil {
\t\treturn nil, ctx.Err()
\t}
\treturn best, bestErr''')
rep('wire[4] > 1 || expected','wire[4] > 2 || expected')
rep('if wire[4] == 1 {\n\t\tcount = 4','if wire[4] != 0 {\n\t\tcount = 4')
rep('raw := streams[0]\n\tif count == 4 {','raw := streams[0]\n\tif wire[4] == 2 {\n\t\tif e := fastqUnpair(streams, n, total, l); e != nil {\n\t\t\treturn nil, e\n\t\t}\n\t}\n\tif count == 4 {')
s+='\n'+pathlib.Path(__file__).with_name('implementation.go.txt').read_text().strip()+'\n'
pathlib.Path(__file__).with_name('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
