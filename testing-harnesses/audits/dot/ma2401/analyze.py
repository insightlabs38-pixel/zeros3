import pathlib, sys
root=pathlib.Path(__file__).parent
p=pathlib.Path(sys.argv[1]) if len(sys.argv)>1 else root/'raw/native.log'
data={}
for line in p.read_text().splitlines():
    if 'MA2401 exact ' not in line:continue
    row=dict(x.split('=',1) for x in line.split('MA2401 exact ',1)[1].split())
    key=int(row['families']),int(row['mode'])
    assert key not in data
    data[key]=row
assert set(data)=={(f,m) for f in (6,24) for m in (0,1)}
print('families,nodes,partitions,largest,stock_slots,local_slots,slot_reduction,stock_alloc,local_alloc')
for f in (6,24):
    a,b=data[f,0],data[f,1]
    assert all(a[k]==b[k] for k in ('nodes','partitions','largest','sha'))
    x,y=int(a['slots']),int(b['slots'])
    assert x>y>0
    print(f,a['nodes'],a['partitions'],a['largest'],x,y,f'{1-y/x:.4%}',a['alloc'],b['alloc'],sep=',')
