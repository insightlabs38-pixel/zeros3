from pathlib import Path
r=Path(__file__).resolve().parent
f=r.parent/'ma1598'/'generate.py'
exec(compile(f.read_text(),str(f),"exec"),{"__file__":str(r/'generate.py')})
p=r/'src'/'zeros3.go';s=p.read_text()
x='var ma1597Mode int\nvar ma1597ReadInline atomic.Int64\ntype ma1598Short struct{r packRunReader; out [4][]byte; errs [4]error}'
assert s.count(x)==1
s=s.replace(x,'''// Short fragmented runs can reuse reader and result storage in their task.
const pipeShortRunRecords=4
type pipeShortRun struct {
	r packRunReader
	out [pipeShortRunRecords][]byte
	errs [pipeShortRunRecords]error
}''')
s=s.replace('ma1598Short','pipeShortRun').replace('ma1597ReadInto','readInto')
s=s.replace('if ma1597Mode!=0 && len(t.locs)<=4 {\n\t\tma1597ReadInline.Add(1)','if len(t.locs)<=pipeShortRunRecords {')
assert 'ma1597' not in s and 'ma1598' not in s
p.write_text(s)
