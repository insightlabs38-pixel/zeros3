"""Deterministic lower bounds on 64-bit Go backing-array/request ownership."""
from itertools import product

def split_arena(values, flags):
    result=[None]*len(values);lo,hi=0,len(values)
    for v,w in zip(values,flags,strict=True):
        if w: result[lo]=v;lo+=1
        else: hi-=1;result[hi]=v
    assert hi==lo
    return result[:lo],result[hi:][::-1]
def split_bitmap(values, flags):
    words=[0]*((len(values)+63)//64)
    for i,x in enumerate(flags):
        if x:words[i//64]|=1<<(i%64)
    return tuple([v for i,v in enumerate(values) if bool(words[i//64]&(1<<(i%64)))==lane]
                 for lane in (True,False))

checks=0
for n in range(17):
    rows=tuple(range(n))
    for f in product((False,True),repeat=n):
        reference=([v for v,w in zip(rows,f) if w],[v for v,w in zip(rows,f) if not w])
        assert split_arena(rows,f)==reference==split_bitmap(rows,f)
        checks+=1
print('exhaustive stable partition',checks)
for n in (1000,16000,160000,1000000):
    for slow in (1,n//100,n//10,n):
        for row in (72,24):
            original=n*row  # held for ordinary-native rejection fallback; do not count as savings
            bitmap=((n+63)//64)*8
            print(f'rows={n:d} auth={slow:d} row_B={row:d} original_B={original:d} '
                  f'arena_peak_B={original:d} bitmap_peak_B={original+bitmap:d} '
                  f'arena_tail_B={original:d} independent_tail_B={slow*row:d}')
