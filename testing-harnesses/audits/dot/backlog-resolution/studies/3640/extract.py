import pathlib,sys,subprocess
p=pathlib.Path(sys.argv[1]);assert subprocess.check_output(['git','hash-object',str(p)],text=True).strip()=='1baf52aba7b0f17a40d9b176629462465becff13';s=p.read_text();d=pathlib.Path(sys.argv[2]);d.mkdir(exist_ok=True)
# exact declarations from current engine; minimal stub for unused limit field
parts=['package main\nimport("errors";"fmt";"sort")\ntype repPQLimits struct{}\nvar repPQErrCorrupt=errors.New("parquetz3: corrupt input")\nvar repPQErrUnsupported=errors.New("parquetz3: unsupported feature")\n']
for a,b in [('type repPQColumn struct {','// Port source: zeros3-z3/parquetz3/meta.go\nfunc repPQreadFull'),('type repPQSpanKind uint8','// Port source: zeros3-z3/parquetz3/meta.go\n// Page is one parsed'),('func repPQcorrupt(','// Port source: zeros3-z3/parquetz3/meta.go\nfunc repPQlimitErr')]:
 start=s.index(a);end=s.index(b,start);parts.append(s[start:end])
stock=''.join(parts);stock=stock.replace('func (f *repPQFile) Spans()', 'func (f *repPQFile) spansSorted()');(d/'span.go').write_text(stock+'\n'+pathlib.Path('studies/3640/ordered.go.txt').read_text())
