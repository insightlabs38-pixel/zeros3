#!/usr/bin/env python3
"""Count charged slices kept by surviving exact page tapes, not by dictionary membership guess."""
from collections import defaultdict
import pathlib,re,sys,hashlib
p=pathlib.Path(sys.argv[1]); profiles={}; tape=defaultdict(dict)
for l in p.read_text().splitlines():
    m=re.search(r'LR328 page=(\d+) partSizes=\[([\d ]+)\] fullDict=(\d+)', l)
    if m:
        k=int(m[1]); v=([int(i) for i in m[2].split()],int(m[3]))
        assert k not in profiles or profiles[k]==v
        profiles[k]=v
    m=re.search(r'LR328 page=(\d+) root=(\d+) selected=\[([\d ]*)\]',l)
    if m:
        pg,k=int(m[1]),int(m[2])
        v=frozenset(int(i) for i in m[3].split())
        assert k not in tape[pg] or tape[pg][k]==v
        tape[pg][k]=v
assert len(profiles)==3
print('page\tretention\troot_records\tnew_live\tsplit_pieces\tphysically_referenced_live_pieces\twhole_bytes_if_retained\tsliced_payload_live\tsliced_payload_reclaimable\tsliced_live_plus_index\tdependencies_per_live_piece')
def rank(i):return hashlib.sha256(str(i).encode()).digest()
for page,(cost,whole) in sorted(profiles.items()):
    all_roots=sorted(tape[page])
    used_before=frozenset().union(*(tape[page].values()))
    for pct in (0,33,50,75,90,99):
        for mode,x in [('hash',sorted(all_roots,key=rank)),('id',all_roots)]:
            keep=x[len(x)*pct//100:]
            survivors=frozenset().union(*(tape[page][k] for k in keep))
            assert len(survivors)<=len(used_before)
            sharing=sum(len(tape[page][k]) for k in keep)/len(survivors) if survivors else 0
            print(page,f'{mode}_drop_{pct}',len(x),len(keep),len(cost),len(survivors),whole if keep else 0,
                  sum(cost[i] for i in survivors),sum(cost[i] for i in used_before-survivors),
                  sum(cost[i]+40 for i in survivors),round(sharing,2),sep='\t')
