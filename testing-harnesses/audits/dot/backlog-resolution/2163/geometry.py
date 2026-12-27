"""Exact sharded growth virtual fill counter geometry reference."""
import itertools,math,random,json
from pathlib import Path
import zarr

def geometry(old,new,outer,inner):
    assert len(old)==len(new)==len(outer)==len(inner) and all(x>0 and y>0 and x%y==0 for x,y in zip(outer,inner))
    grid=[(n+c-1)//c for n,c in zip(new,outer)]
    per=[c//u for c,u in zip(outer,inner)]
    total=[g*p for g,p in zip(grid,per)]
    inside=[t if n<=o else o//u for o,n,u,t in zip(old,new,inner,total)]
    return grid,per,inside,math.prod(total)-math.prod(inside)
def count_cell(c,per,inside):
    valid=[max(0,min(p,b-x*p)) for x,p,b in zip(c,per,inside)]
    return math.prod(per)-math.prod(valid)
def oracle_cell(c,old,new,outer,inner,per):
    n=0
    for u in itertools.product(*(range(k) for k in per)):
        at=[x*w+y*z for x,w,y,z in zip(c,outer,u,inner)]
        n+=not all(min(x+w,b)<=a for x,w,b,a in zip(at,inner,new,old))
    return n
rnd=random.Random(2163);cases=0;cells=0
for dims in (0,1,2,3,4):
    for _ in range(100):
        inner=[rnd.randint(1,4) for _ in range(dims)];outer=[x*rnd.randint(1,3) for x in inner]
        old=[rnd.randint(0,9) for _ in range(dims)];new=[rnd.randint(0,9) for _ in range(dims)]
        grid,per,ins,want=geometry(old,new,outer,inner);actual=0
        for c in itertools.product(*(range(k) for k in grid)):
            n=oracle_cell(c,old,new,outer,inner,per);assert n==count_cell(c,per,ins)
            actual+=n;cells+=1
        assert actual==want;cases+=1
print(json.dumps(dict(random_cases=cases,enumerated_outer_cells=cells)),flush=True)
for name,p in [('actual-small','/tmp/zs-resume/studies/2143/actual/small-sharded'),('actual-weather','/tmp/zs-resume/studies/2095/weather/weather-sharded')]:
    root=Path(p);a=zarr.open_array(p,mode='r');old=tuple(a.shape);outer=a.shards;inner=a.chunks
    assert outer is not None
    for new in (tuple(x+y//2+1 for x,y in zip(old,inner)),tuple(max(0,x//2) if i%2 else x+y+3 for i,(x,y) in enumerate(zip(old,inner)))):
        grid,per,ins,outside=geometry(old,new,outer,inner);present=set()
        for f in root.rglob('*'):
            if f.is_file() and f.name!='zarr.json':
                q=str(f.relative_to(root)).split('/');assert q[0]=='c'
                c=tuple(map(int,q[1:]))
                if all(x<g for x,g in zip(c,grid)):present.add(c)
        actual=sum(oracle_cell(c,old,new,outer,inner,per) for c in itertools.product(*(range(g) for g in grid)))
        assert actual==outside
        removed=sum(count_cell(c,per,ins) for c in present)
        exact_present=sum(oracle_cell(c,old,new,outer,inner,per) for c in present);assert removed==exact_present
        print(json.dumps(dict(name=name,old=old,new=new,outer=outer,inner=inner,actual_present=len(present),outer_grid=math.prod(grid),all_outside_units=outside,present_outside_units=removed,absent_virtual_units=outside-removed)),flush=True)
old=(1<<24,1<<9);new=(1<<25,1<<10);outer=(128,128);inner=(32,32)
grid,per,ins,outside=geometry(old,new,outer,inner)
present=[(0,0),((1<<24)//128-1,3),((1<<25)//128-1,7)]
print(json.dumps(dict(name='huge geometry only',old=old,new=new,grid=grid,inner_per_outer=per,outside_units=outside,absent_virtual_units=outside-sum(count_cell(c,per,ins) for c in present))),flush=True)
