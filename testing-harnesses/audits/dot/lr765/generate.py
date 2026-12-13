from pathlib import Path
import sys
s=Path('lr755/read.go').read_text()
s=s[:s.index('type totals755')]
for name in ['cmp','fmt','slices','strings']:
 s=s.replace('\t"'+name+'"\n','')
s=s.replace('\t\tseen := map[[32]byte]bool{}\n','')
old='''			if !seen[d] {
				seen[d] = true
				row.digests = append(row.digests, d)
			}'''
assert old in s
s=s.replace(old,'			row.digests = append(row.digests, d)')
Path(sys.argv[1]).write_text(s)
