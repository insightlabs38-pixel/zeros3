"""Replay request-local pack-window accounting from numeric native receipts."""
from pathlib import Path
import re
import sys

PRESET = 4

def read(layout):
    rows, dictionaries, requests = {}, {}, []
    for line in layout.read_text().splitlines():
        kind, *cols = line.split()
        if kind == 'R':
            k, *row = map(int, cols)
            rows[k] = tuple(row)
        elif kind == 'D':
            x = tuple(map(int, cols))
            dictionaries[x[0]] = x
        else:
            assert kind == 'Q'
            requests.append((int(cols[0]), [tuple(map(int,x.split(':'))) for x in cols[1:]]))
    return rows,dictionaries,requests

def model(receipt,window):
    rows,dictionaries,requests=read(receipt)
    count,p95,files,wire=[0]*8,[0]*8,[0]*8,[0]*8
    samples=[[] for _ in range(8)]
    for manifest,chunks in requests:
        for mode in range(8):
            windows,read_files,used=set(),set(),set()
            def add_interval(v):
                f,off,n,h,c=v
                wire[mode]+=n+h
                read_files.add(f)
                windows.update((f,k) for k in range((off-h)//window,(off+n-1)//window+1))
            def add(k):
                v=rows[k]
                if (mode&2)==0 and v[4]==PRESET and v[0] not in used:
                    add_interval(dictionaries[v[0]])
                    used.add(v[0])
                add_interval(v)
            if (mode&1)==0:
                add(manifest)
            stop,done=(4096 if (mode&4)==0 else float('inf')),0
            for k,size in chunks:
                if done>=stop:break
                add(k)
                done+=size
            count[mode]+=len(windows)
            samples[mode].append(len(windows))
            files[mode]+=len(read_files)
    for mode,values in enumerate(samples):
        v=sorted(values)
        p95[mode]=v[(len(v)-1)*95//100]
    return count,p95,files,wire

def controls(root,log):
    rx=re.compile(r'family=(\w+) metadata=(\w+) arm=(\d+) window=(\d+).*?count=\[([0-9 ]+)\] p95=\[([0-9 ]+)\] touched_files=\[([0-9 ]+)\] recordwire=\[([0-9 ]+)\]')
    n=0
    for fam,meta,arm,w,*a in rx.findall(log.read_text()):
        p=root/f'layout-{fam}-{meta}-{arm}.tsv'
        assert p.is_file(),p
        got=model(p,int(w))
        assert got==tuple(list(map(int,x.split())) for x in a), (fam,meta,arm,w,got,a)
        n+=1
    assert n==48,n
    print('All',n,'native modeled layout rows replayed exactly from numeric receipts.')
if __name__=='__main__':
    controls(Path(sys.argv[1]),Path(sys.argv[2]))
