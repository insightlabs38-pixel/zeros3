from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma879/pristine/zeros3.go').read_text()
a=s.index('func zipReadRange(');b=s.index('// 16e4. Grouped authority',a);r=s[a:b]
old='var plain io.ReaderAt = body\n\tif j > i {\n\t\tlast := &segs[j-1]\n\t\tplain = &zipAhead{ra: body, size: last.plain + last.plainLen} // never past what the range replays\n\t}'
assert r.count(old)==1
r=r.replace(old,'''var plain io.ReaderAt=body
 if j>i{
  mode:=ma954Mode.Load()
  last:=&segs[j-1]
  bound:=last.plain+last.plainLen
  if mode&2!=0&&last.kind==zipSegStored&&last.plainLen>=256<<10 {
    bound=last.plain+min(last.plainLen,end-last.out)
  }
  if !(mode&1!=0&&j==i+1&&last.kind==zipSegStored&&n<=64<<10) {
    plain=&zipAhead{ra:body,size:bound}
  }
 }''',1)
anchor='var plain io.ReaderAt=body'
assert r.count(anchor)==1
r=r.replace(anchor,'base:=&ma954Reads{r:body, calls:&ma954BodyCalls, ask:&ma954BodyBytes}\n var plain io.ReaderAt=base')
r=r.replace('&zipAhead{ra:body,size:bound}','&zipAhead{ra:base,size:bound}')
(p/'src/zeros3.go').write_text(s[:a]+r+s[b:])
