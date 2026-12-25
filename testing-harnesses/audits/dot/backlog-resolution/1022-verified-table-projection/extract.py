from pathlib import Path
import laspy, numpy as np, hashlib, sys
root=Path(sys.argv[1]);out=Path(sys.argv[2]);out.mkdir(exist_ok=True)
seen=set()
for p in [root/'pdal-autzen-real.laz',root/'pdal-color.las',root/'laspy-simple.las',root/'liblas-autzen.las',root/'pdal-utm.las', root/'pdal-liblas-test-real.laz']:
    with laspy.open(p) as r:
        count=r.header.point_count;dtype=r.header.point_format.dtype();width=dtype.itemsize
        fields=sorted((v[1],v[0].itemsize,k) for k,v in dtype.fields.items())
        assert sum(n for _,n,_ in fields)==width
        n=min(count,120000 if count>2000 else count)
        for phase,start in [('dev',0),('hold',count-n)] if count>2*n else [('control',0)]:
            if p.name=='pdal-liblas-test-real.laz':
                with laspy.open(p) as sequential:
                    left=start
                    while left:
                        step=min(left,120000); assert len(sequential.read_points(step))==step; left-=step
                    pts=sequential.read_points(n)
            else:
                r.seek(start);pts=r.read_points(n)
            assert len(pts)==n
            b=pts.array.tobytes();assert len(b)==n*width
            h=hashlib.sha256(b).hexdigest()
            if h in seen:print('duplicate',p.name,phase,h);continue
            seen.add(h)
            name=f'{p.stem}-{phase}-{width}'
            (out/(name+'.bin')).write_bytes(b)
            schema=','.join(str(n) for off,n,k in fields);(out/(name+'.schema')).write_text(schema+'\n')
            print(name,'count',count,'start',start,'rows',n,'bytes',len(b),'width',width,'fields',schema,'sha256',h,'source',hashlib.sha256(p.read_bytes()).hexdigest())
print('laspy',laspy.__version__,'numpy',np.__version__)
