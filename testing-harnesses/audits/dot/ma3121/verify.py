from pathlib import Path
import hashlib
import sys
r=Path(sys.argv[1])
d=r/'ma3121'
modified={'zeros3.go','zeros3_df95_test.go','zeros3_df96_test.go'}
n=0
for line in (d/'source/root-blobs.tsv').read_text().splitlines():
    sha,mode,size,name=line.split('\t')
    assert mode=='100644' and '/' not in name, name
    p=d/'upstream'/name if name in modified or name=="zeros3_df92_test.go" else r/'ma3062/src'/name
    b=p.read_bytes()
    h=hashlib.sha1(b'blob '+str(len(b)).encode()+b'\0'+b).hexdigest()
    assert h==sha and len(b)==int(size), (name,h,sha,len(b),size)
    if name in modified:
        print(f"{name}: exact {sha} ({size} bytes)")
    n+=1
assert n==365
print(f"MA3121 exact DF95/96 root blobs={n}; DF94 unchanged roots={n-len(modified)}")
