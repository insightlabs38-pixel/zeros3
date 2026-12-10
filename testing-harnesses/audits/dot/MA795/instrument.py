from pathlib import Path
p=Path(__file__).parent/'source'/'zeros3.go';s=p.read_text()
mark='var ma787PayloadOnly bool'
assert s.count(mark)==1
s=s.replace(mark,mark+'\nvar ma795LZ4Calls atomic.Int64')
i=s.index('func repSSdecodeLZ4Block(');j=s.index('func repSSreplayLZ4Block(',i)
seg=s[i:j]
mark='	if ma787PayloadOnly {'
assert seg.count(mark)==1
p.unlink();p.write_text(s[:i]+seg.replace(mark,mark+'\n\t\tma795LZ4Calls.Add(1)')+s[j:])
