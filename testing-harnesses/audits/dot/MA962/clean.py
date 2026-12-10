from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma879/pristine/zeros3.go').read_text()
a=s.index('func zipReadRange(');b=s.index('// 16e4. Grouped authority',a);r=s[a:b]
old='if j-i < 8 || workers < 2 {'
assert r.count(old)==1
r=r.replace(old,'''parallel := j-i >= 8 && workers >= 2
 if parallel {
  // Raw headers and STORED copies need no DEFLATE worker batch.
  parallel=false
  for k:=i;k<j;k++ {
   if segs[k].kind==zipSegDeflate {parallel=true;break}
  }
 }
 if !parallel {''')
(p/'source'/'zeros3.go').write_text(s[:a]+r+s[b:])
