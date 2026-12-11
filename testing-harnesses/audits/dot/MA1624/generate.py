from pathlib import Path
r=Path(__file__).resolve().parent;f=r.parent/'ma1621'/'generate.py'
exec(compile(f.read_text(),str(f),"exec"),{"__file__":str(r/'generate.py')})
p=r/'src'/'zeros3.go';s=p.read_text()
s=s.replace('var ma1621Mode bool\nvar ma1621Reads,ma1621Hits atomic.Int64\n','')
s=s.replace('type ma1621Leaf struct','// partReplayLeafMemo retains only one already verified leaf.\ntype partReplayLeafMemo struct')
s=s.replace('ma1621Leaf','partReplayLeafMemo')
s=s.replace('\n\t\tma1621Reads.Add(1)','').replace('\n\t\t\t\t\tma1621Hits.Add(1)','')
s=s.replace('ma1621Mode&&in!=nil','in!=nil')
x='''			in.leafMemo[in.leafNext]=partReplayLeafMemo{sum:key,total:total-before,refs:slices.Clone(refs[from:])}'''
assert s.count(x)==1
s=s.replace(x,'''			// The second sighting pays for a shallow leaf copy. Do not
			// keep the whole roster's much larger backing slice alive.
			in.leafMemo[in.leafNext]=partReplayLeafMemo{sum:key,total:total-before,refs:slices.Clone(refs[from:])}''')
assert 'ma1621' not in s
p.write_text(s)
