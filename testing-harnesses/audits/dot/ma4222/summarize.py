from pathlib import Path
import re,sys
def read(path):
    p,s,q={}, {}, []
    for l in Path(path).read_text().splitlines():
        if " MA4222 " not in l:continue
        a=l.split(" MA4222 ",1)[1]
        x=dict(re.findall(r'(\w+)=([\w.:-]+)',a))
        if a.startswith("pair "):
            k=tuple(x.pop(str(t)) for t in ('fixture','width','parsed_cache','first'))
            assert k not in p
            assert int(x['sum'])==int(x['part1'])+int(x['part2'])
            p[k]=x
        elif a.startswith("physical "):
            k=x['fixture'],x['width']
            s[k]=tuple(x[t] for t in ('parts','external','blocks','files'))
        elif a.startswith('exact:'):q.append(a)
    assert len(p)==32 and len(s)==8 and len(q)==2
    return p,s,q
a,b=map(read,sys.argv[1:])
assert a==b
for k,v in sorted(a[0].items()):print(*k,*v.values())
print('exact pair rows=32; ext4 rows=8; finished fixture controls=2, same in both lanes.')
