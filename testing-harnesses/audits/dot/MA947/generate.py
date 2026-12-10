from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma879/pristine/zeros3.go').read_text()
a=s.index('func zipReadRange(');b=s.index('// 16e4. Grouped authority',a)
r=s[a:b]
old='if j-i < 8 || workers < 2 {'
assert r.count(old)==1
r=r.replace(old,'''serial:=j-i < 8 || workers < 2
 mode:=ma947Mode.Load()
 if !serial&&mode!=0 {
  bound:=int64(1);if mode==2{bound=128<<10}
  var work int64
  for k:=i;k<j;k++{if segs[k].kind==zipSegDeflate{work+=segs[k].plainLen;if work>=bound{break}}}
  serial=work<bound
 }
 if serial {''')
(p/'src/zeros3.go').write_text(s[:a]+r+s[b:])
