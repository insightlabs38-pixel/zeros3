from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma879/pristine/zeros3.go').read_text()
a=s.index('func zipReadRange(');b=s.index('// 16e4. Grouped authority',a)
r=s[a:b]
old='plain = &zipAhead{ra: body, size: last.plain + last.plainLen} // never past what the range replays'
assert r.count(old)==1
r=r.replace(old,'''limit:=last.plain+last.plainLen
 if last.kind==zipSegStored&&last.plainLen>=256<<10 {
  // Stored bytes directly address plaintext. Do not read the otherwise
  // untouched remainder of a large final stored entry for a short range.
  limit=last.plain+min(last.plainLen,end-last.out)
 }
 plain=&zipAhead{ra:body,size:limit}''')
(p/'source/zeros3.go').write_text(s[:a]+r+s[b:])
