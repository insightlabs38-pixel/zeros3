from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) reconEstimate(');b=s.index('// selectPacks adds',a)
q=s[a:b]
q=q.replace('func (s *Store) reconEstimate(', 'func (s *Store) ma1716Estimate(')
o='	var vpack, voff, vlog'
assert q.count(o)==1
q=q.replace(o,'	writeHeader:=packRecHdr(s.packFormatV2())\n'+o)
q=q.replace('voff + packRecordHeaderSize','voff + writeHeader').replace('voff += packRecordHeaderSize','voff += writeHeader')
q=q.replace('got [][32]byte) int','got [][32]byte,planned bool) int')
q=q.replace('for w := (p[1] - packRecordHeaderSize)', '''header:=writeHeader
			if !planned {header=st.packs[loc.pack].recHdr()}
			for w := (p[1] - header)''')
q=q.replace('count(cur, got)','count(cur, got,false)').replace('count(plan, got)','count(plan, got,true)')
p.write_text(s[:b]+q+s[b:])
