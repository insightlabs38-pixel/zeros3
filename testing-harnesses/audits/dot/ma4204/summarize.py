"""Absolute representation source bytes, not signed HTTP wire or wall time."""
from pathlib import Path
import re,sys
def load(path):
    ranges={}
    physical={}
    matched=0
    for row in Path(path).read_text().splitlines():
        if 'MA4204 exact' in row:
            matched+=1
        if ' MA4204 ' not in row:
            continue
        _,s=row.split(' MA4204 ',1)
        x=dict(re.findall(r'([\w]+)=([-\w.]+)',s))
        if s.startswith('source '):
            f,w,q=x['fixture'],int(x['width']),x['range']
            assert (f,w,q) not in ranges
            z=re.search(r'Components:(\d+) Bytes:(\d+) Nodes:(\d+) Pages:(\d+)',s)
            ranges[f,w,q]=int(x['stored']),*(map(int,z.groups()))
        elif s.startswith('physical '):
            f,w=x['fixture'],int(x['width'])
            physical[f,w]=tuple(int(x[n]) for n in ('footer','parts','external','blocks','files'))
    assert len(ranges)==88 and len(physical)==8 and matched==2, (len(ranges),len(physical),matched)
    return ranges,physical
def verify(a,b):
    x,p=load(a);y,q=load(b)
    assert x==y
    assert p==q
    arms=[0,-8,-32,-64]
    for f in sorted({f for f,_,_ in x}):
        print(f, 'stock inline8 end16 end64')
        for n in ('tail','suffix4','suffix8','suffix16','suffix32','suffix64','footer-whole','typed'):
            print(n,*(f"{x[f,w,n][0]}:{x[f,w,n][1]}" for w in arms))
        print('allocated',*(p[f,w][3] for w in arms))
    print('All 88 range rows and 8 block layouts matched normal/race.')
if __name__=='__main__':verify(*sys.argv[1:])
