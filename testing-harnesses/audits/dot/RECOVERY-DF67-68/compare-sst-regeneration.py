from pathlib import Path
import hashlib
import sys

left,right=map(Path,sys.argv[1:])
for n in ('wide_plain','wide_snappy'):
    a=(left/(n+'.sst')).read_bytes();b=(right/(n+'.sst')).read_bytes()
    mismatches=[i for i,(x,y) in enumerate(zip(a,b)) if x!=y]
    print(n,len(a),len(b),hashlib.sha256(a).hexdigest(),hashlib.sha256(b).hexdigest(),
          'different_positions',len(mismatches),'first',min(mismatches,default=-1),
          'last',max(mismatches,default=-1),'max_distance_from_eof',
          len(a)-min(mismatches) if mismatches else 0)
    assert len(a)==len(b) and len(mismatches)<80 and all(i>=len(a)-8192 for i in mismatches)
