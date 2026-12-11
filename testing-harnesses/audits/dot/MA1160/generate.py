from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1157/src/zeros3.go').read_text()
a=s.index('func ma1155Fast');b=s.index('\n}',a)+2
f=s[a:b]
for old,new in [
 ('if mode&1 != 0 {','if mode&1 != 0 && (mode&4 == 0 || len(rawKey) >= 128 || len(p.Key) >= 128) {'),
 ('if mode&2 != 0 && slot == 1 {','if mode&2 != 0 && slot == 1 && (mode&4 == 0 || len(val) >= 128) {'),
 ('if ok && mode&2 != 0 {','if ok && mode&2 != 0 && (mode&4 == 0 || rawKey != nil) {'),
]:
 assert f.count(old)==1,old
 f=f.replace(old,new,1)
s=s[:a]+f+s[b:]
old='if ma1157Replay.Load() {'
assert s.count(old)==1
s=s.replace(old,'if mode:=ma1160Mode.Load();mode!=0&&(mode!=3||len(rec.payload)>=640){\n flags:=3;if mode==2{flags=7}',1)
old='ma1155JSON(rec.payload, s.replayIn, 3)'
assert s.count(old)==1
s=s.replace(old,'ma1155JSON(rec.payload,s.replayIn,flags)',1)
(p/'src/zeros3.go').write_text(s)
