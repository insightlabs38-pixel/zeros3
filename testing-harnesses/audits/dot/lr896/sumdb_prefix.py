"""Fetch and count actual historical prefixes from the public Go checksum log."""
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
from subprocess import check_output
import importlib.util
import hashlib
import json

HERE=Path(__file__).resolve().parent
src=HERE.parent/"lr895/curl_alignment.py"
assert hashlib.sha256(src.read_bytes()).hexdigest()=='4f6bbf0661945336f62efc068dce9e4a05174afe0ac5ae9ca4a74f6993a0b4d0'
spec=importlib.util.spec_from_file_location("count_alignment",src)
m=importlib.util.module_from_spec(spec)
spec.loader.exec_module(m)
FIXTURES=HERE/"tmp"/"tiles"
FIXTURES.mkdir(parents=True,exist_ok=True)
STARTS=(0,120,810)
LENGTHS=(48,96,144,192,240,256)

def request(args):
    tile, width=args
    url=f'https://sum.golang.org/tile/8/data/{tile:03d}'
    if width!=256:url+=f'.p/{width}'
    path=FIXTURES/f'{tile:03d}-{width:03d}.txt'
    if path.is_file():
        data=path.read_bytes()
    else:
        data=check_output(['curl','-fsSL','--retry','1','--connect-timeout','10','--max-time','25',url])
        path.write_bytes(data)
    if not 0<len(data)<400000:
        raise RuntimeError('unexpected fixture size')
    return tile,width,url,data

args=[(start+n,w) for start in STARTS for n in range(7) for w in ((256,) if n<6 else LENGTHS)]
with ThreadPoolExecutor(max_workers=5) as pool:
    raw=list(pool.map(request,args))
d={(n,w):b for n,w,_,b in raw}
print(json.dumps(dict(tiles=[dict(tile=n,width=w,url=u,bytes=len(b),sha256=m.identity(b).hex()) for n,w,u,b in raw]),sort_keys=True))
cohorts=[]
for start in STARTS:
    past=b''.join(d[start+n,256] for n in range(6))
    end=d[start+6,256]
    assert len(past)>128<<10
    seq=[]
    for width in LENGTHS:
        last=d[start+6,width]
        assert end.startswith(last)
        body=past+last
        seq.append((m.identity(body),m.pieces(body)))
    assert len(m.distinct(seq))==len(LENGTHS)
    cohorts.append(seq)
all_bodies=m.distinct([body for co in cohorts for body in co])
assert len(all_bodies)==len(STARTS)*len(LENGTHS)
for kind,groups in [('prefix-cohorts',cohorts),('global-digest-order',[sorted(all_bodies)])]:
    for cap in (128<<10,256<<10,1<<20):
        ref=m.count(groups,cap,1,m.PIECE)
        for width in (1,2,4,8):
            out=m.count(groups,cap,width,m.PIECE)
            assert out['piece_visits']==ref['piece_visits']
            print(json.dumps(dict(case=kind,cap=cap,width=width,bodies=len(all_bodies),**out),sort_keys=True))
