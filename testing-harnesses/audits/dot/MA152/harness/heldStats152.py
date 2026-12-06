from pathlib import Path
import sys
cases={}
for line in Path(sys.argv[1]).read_text().splitlines():
    if line.startswith('GATE152\t'):
        _,name,j,front,back,n,stored,codec=line.split()
        cases.setdefault(name,[]).append((front=='true',back=='true',int(n),int(stored),int(codec)))
assert len(cases)==14,len(cases)
print("family windows prefix_admit union_admit meaningful_pack_records missed_prefix_B missed_union_B wasted_prefix_calls wasted_union_calls baseline_input_B")
for name,rows in cases.items():
    # Only count a native measurement as useful if actual emitted byte savings reach 1/16.
    useful=lambda n,s:16*s<=15*n
    print(name,len(rows),sum(a for a,b,n,s,c in rows),sum(a or b for a,b,n,s,c in rows),
          sum(useful(n,s) for a,b,n,s,c in rows),
          sum(n-s for a,b,n,s,c in rows if not a and useful(n,s)),
          sum(n-s for a,b,n,s,c in rows if not(a or b) and useful(n,s)),
          sum(a and not useful(n,s) for a,b,n,s,c in rows),
          sum((a or b) and not useful(n,s) for a,b,n,s,c in rows),
          sum(n for a,b,n,s,c in rows))
