#!/usr/bin/env python3
import sys
from pathlib import Path
s=Path(sys.argv[1]).read_text()
a=s.index('func lzrcVirtual158(')
s=s[a:].replace('func lzrcVirtual158(dst, dictionary, src []byte, m *lzrcModel) error {',
                'func lzrcTrace196(dst, dictionary, src []byte, m *lzrcModel, q *trace196) error {')
s=s.replace('var prev uint32','q.literals++\n\t\t\tvar prev uint32')
s=s.replace('mb := uint32(lzrcHistory158(dictionary, dst, pos-int(reps[0])))','''if pos-int(reps[0])<start{q.literalPrefix++}
				mb := uint32(lzrcHistory158(dictionary, dst, pos-int(reps[0])))''')
s=s.replace('dst[pos-start] = lzrcHistory158(dictionary, dst, pos-int(reps[0]))',
'''q.shortcuts++
					if pos-int(reps[0])<start{q.shortPrefix++}
					dst[pos-start] = lzrcHistory158(dictionary, dst, pos-int(reps[0]))''')
s=s.replace('lzrcVirtualCopy158(dictionary, dst, pos-start, dist, int(n))',
'''q.matches++
		q.matchBytes+=int(n)
		prefixN:=0
		if pos-dist<start{
			q.external++
			prefixN=min(int(n),start-(pos-dist))
			q.externalBytes+=prefixN
			if prefixN<int(n){q.cross++}
		}
		m:=int(n)-prefixN
		if m>dist{q.overlap++;q.overlapBytes+=m}
		if m>=40&&(dist==1||dist==2||dist==4||dist==8) && m>dist{q.word40++;q.word40Bytes+=m}
		lzrcVirtualCopy158(dictionary,dst,pos-start,dist,int(n))''')
print('package main\ntype trace196 struct { literals,literalPrefix,shortcuts,shortPrefix,matches,matchBytes,external,externalBytes,cross,overlap,overlapBytes,word40,word40Bytes int }\n'+s)
