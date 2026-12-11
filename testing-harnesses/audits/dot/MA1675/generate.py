from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1])
for batch in (1667,1674):
 subprocess.run([sys.executable,f"ma{batch}/generate.py",str(p)],check=True)
s=p.read_text()
o='''		*p=slices.Grow((*p)[:0],int(n))[:int(n)]
		buf=*p'''
assert s.count(o)==1
s=s.replace(o,'''		buf=takeListRecordScratch(p,int(n))''')
a=s.index('func (st *packState) readPackedRecord(')
s=s[:a]+'''// A LIST owns this buffer and never grows it beyond the record reuse limit.
const listRecordScratchMax = 64 << 10

func takeListRecordScratch(p *[]byte,n int) []byte {
	if n>listRecordScratchMax{return make([]byte,n)}
	if cap(*p)<n {
		*p=make([]byte,min(listRecordScratchMax,max(n,2*cap(*p))))
	}
	return (*p)[:n]
}

'''+s[a:]
a=s.index('func (st *packState) readPackedRecord(');b=s.index('// decodePackPayload turns',a)
q=s[a:b].replace('n<=64<<10','n<=listRecordScratchMax')
assert q!=s[a:b]
p.write_text(s[:a]+q+s[b:])
