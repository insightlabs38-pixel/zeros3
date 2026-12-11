from pathlib import Path
r=Path(__file__).resolve().parent
up=r.parent/'ma1619'/'generate.py'
exec(compile(up.read_text(),str(up),"exec"),{"__file__":str(r/'generate.py')})
p=r/'src'/'zeros3.go';s=p.read_text()
s=s.replace('var ma1619Slots int\nvar ma1619Reads atomic.Int64\n','')
s=s.replace('type ma1619Memo struct','// partReplayMemo holds a verified, immutable roster only during replay.\ntype partReplayMemo struct')
s=s.replace('ma1619Memo','partReplayMemo')
s=s.replace('in!=nil&&ma1619Slots>0','in!=nil').replace('range in.partMemos[:ma1619Slots]','range in.partMemos')
s=s.replace('\n\t\tma1619Reads.Add(1)','')
s=s.replace('if ma1619Slots>0 && len(refs)<=4096 {','if len(refs)<=4096 {')
s=s.replace('(in.partNext+1)%ma1619Slots','(in.partNext+1)%len(in.partMemos)')
assert 'ma1619' not in s
p.write_text(s)
