import collections,sys,tarfile
from pathlib import Path
special=set(b'"\'&<>')
def plain(c):return 32<=c<128 and c not in special
def runs(key, cutoff):
    """Upper-bound straightforward eight-byte checks, no timing estimate."""
    i=windows=skipped=0
    if len(key)<cutoff:return 0,0
    while i+8<=len(key):
        windows+=1
        if all(map(plain,key[i:i+8])):
            skipped+=8;i+=8
        else:
            i+=1
    return windows,skipped
def summarize(label,keys):
    print(label,'keys',len(keys),'bytes',sum(map(len,keys)))
    for cutoff in (16,32,48,64,96,128):
        eligible=[k for k in keys if len(k)>=cutoff]
        counts=[runs(k,cutoff) for k in eligible]
        print('cutoff',cutoff,'eligible',len(eligible),'bytes',sum(map(len,eligible)),
              'word_checks',sum(v[0] for v in counts),'bytes_skipped',sum(v[1] for v in counts))
for p in map(Path,sys.argv[1:]):
    with tarfile.open(p) as t:
        k=[o.name.split('/',1)[1].encode('utf-8','surrogateescape') for o in t if o.isfile()]
    summarize(p.name,k)
summarize('synthetic', [b'a'*900,b'abc&'*225, b'a'*895+b'\xff\x7f<>&',
    b'00/0123'*130, ('abc語'*130).encode('utf-8'), b'x'*63,b'x'*64])
