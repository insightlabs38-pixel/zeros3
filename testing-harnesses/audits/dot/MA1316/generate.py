from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1312/src/zeros3.go').read_text()
i=s.index('func visitPruneFrames(');j=s.index('// ApplyHistoryPrune durably',i)
g=s[i:j].replace('func visitPruneFrames(','func ma1316ReuseVisit(',1)
a='for start := 0; start < len(vs); {'
assert g.count(a)==1
g=g.replace(a,'''var buf bytes.Buffer
    enc:=json.NewEncoder(&buf)
    '''+a,1)
a='''b, e := json.Marshal(rb)
		if e != nil {
			return e
		}
		if e := use(b); e != nil {
			return e
		}'''
assert g.count(a)==1
g=g.replace(a,'''buf.Reset()
   if e:=enc.Encode(rb);e!=nil{return e}
   span:=buf.Bytes()
   // Encoder.Encode writes one newline after JSON; the journal's wire
   // uses just the object. The caller borrows span until use returns.
   if len(span)==0||span[len(span)-1]!='\\n'{return errors.New("test: missing encoder newline")}
   if e:=use(span[:len(span)-1:len(span)-1]);e!=nil{return e}''')
(p/'src/ma1316_test.go').write_text((p/'fixture.go.txt').read_text().replace('// INSERT REUSABLE ENCODER',g))
