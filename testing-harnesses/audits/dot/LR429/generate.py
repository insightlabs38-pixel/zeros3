from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'lr426/src/lr426_test.go').read_text().replace('TestLR426FixedBudget','TestLR429WindowBudgetFloor')
for a,b in [
 ('[]int64{4, 8}','[]int64{4096}'),
 ('[3][3]int64{{0, 1, 2}, {1, 2, 0}, {2, 0, 1}}','[4][4]int64{{0,256,512,768},{256,512,768,0},{512,768,0,256},{768,0,256,512}}'),
 ('(total - ws) << 20','(total - ws) << 10'),
 ('ws << 20','ws << 10'),
 ('total<<20','total<<10'),
 ('if ws == 0 && win.Hits != 0 || ws != 0 && win.Hits == 0 {','if ws == 0 && (win.Hits != 0 || win.Misses != 0) || ws >= 512 && win.Hits == 0 || ws == 256 && win.Misses == 0 {'),
 ('cap=%d regime=%s','cap_kib=%d regime=%s'),
 ('windecode=%d charges=','windecode=%d winmiss=%d winbytes=%d charges='),
 ('win.DecodeNS, maxCap','win.DecodeNS, win.Misses, win.Bytes, maxCap'),
]:
 assert s.count(a)==1,a
 s=s.replace(a,b,1)
(p/'src/lr429_test.go').write_text(s)
