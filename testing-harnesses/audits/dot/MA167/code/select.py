#!/usr/bin/env python3
from pathlib import Path
import sys
import re
s=Path(sys.argv[1]).read_text()
variant=sys.argv[2]
assert variant in ('selected','paired')
if variant=='selected':
 s=re.sub(r"\n\tpartDigest167[ \t]+map\[\[32\]byte\]string", "", s, count=1)
 s=s.replace('partWitness167 []partWitness167','partWitness167 []partWitness167\n\tpartWitnessRefs167 int',1)
 s=s.replace('var partMode167 atomic.Uint32','')
 s=s.replace('var partPageReads167 atomic.Int64','')
 s=s.replace('mode := partMode167.Load()','')
 s=s.replace('in != nil && mode&1 != 0','in != nil')
 s=s.replace('in != nil && mode&4 != 0','in != nil')
 s=s.replace('\n\t\tpartPageReads167.Add(1)','')
 i=s.index('\t\t\tvar digest string',s.index('func (s *Store) multipartPageRefs('))
 j=s.index('\n\t\t\trefs = append',i)
 s=s[:i]+'''			digest:=hex.EncodeToString(row[:sha256.Size])'''+s[j:]
 i=s.index('if witness == nil && mode&1 != 0 && len(refs) <= 1024 {')
 j=s.index('\n\t\t\tin.partWitness167 = append',i)
 s=s[:i]+'''if witness == nil && len(refs) <= 1024 {
			const entries, refsBudget = 48, 12288
			for len(in.partWitness167) >= entries || in.partWitnessRefs167+len(refs)>refsBudget {
				k:=len(in.partWitness167)-1
				in.partWitnessRefs167-=len(in.partWitness167[k].refs)
				in.partWitness167[k]=partWitness167{}
				in.partWitness167=in.partWitness167[:k]
			}
			in.partWitnessRefs167+=len(refs)'''+s[j:]
 assert 'mode&' not in s[s.index('func (s *Store) multipartPageRefs('):s.index('\nconst multipartAdoptFeature')]
else:
 s=s.replace('partWitness167 []partWitness167','partWitness167 []partWitness167\n\tpartWitnessRefs167 int',1)
 s=s.replace('''			if len(in.partWitness167) >= n {
				in.partWitness167 = in.partWitness167[:n-1]
			}''','''			for len(in.partWitness167)>=n||in.partWitnessRefs167+len(refs)>12288 {
				k:=len(in.partWitness167)-1
				in.partWitnessRefs167-=len(in.partWitness167[k].refs)
				in.partWitness167[k]=partWitness167{}
				in.partWitness167=in.partWitness167[:k]
			}
			in.partWitnessRefs167+=len(refs)''')
sys.stdout.write(s)
