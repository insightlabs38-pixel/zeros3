from pathlib import Path
import hashlib
import json
import shutil
import sqlite3
import struct
import zlib

BASE=Path(__file__).resolve().parent
MASKS=[('native',0),('rightmost',1),('all-children',2)]


def write_row(n,ps):
    want=(127+n%260) if ps==512 else (780+n%1024+(6600 if n%23==0 else 0))
    return n, 'category-%02d'%(n%39), hashlib.shake_256(f'{ps}:{n}'.encode()).digest(want)


def fixtures(ps):
    folder=BASE/'data'/str(ps)
    folder.mkdir(parents=True,exist_ok=True)
    names=['initial','mutated','incremental','rebuilt']
    paths=[folder/f'{s}.db' for s in names]
    if all(p.exists() for p in paths):
        return list(zip(names,paths))
    work=folder/'fixture.pending'
    if work.exists():
        work.unlink()
    n=14000 if ps==512 else 4200
    with sqlite3.connect(work) as c:
        c.execute(f'pragma page_size={ps}')
        c.execute('pragma auto_vacuum=incremental')
        c.execute('pragma journal_mode=delete')
        c.execute('create table T(id integer primary key, lane text, body blob)')
        step=14187 if ps==512 else 4201
        # Fixed stable non-physical initial insertion order, without changing total row count.
        ids=list(range(n))[::2]+list(range(n))[1::2]
        c.executemany('insert into T values (?,?,?)',(write_row(i,ps) for i in ids))
        c.execute('create index L on T(lane,id)')
        c.commit()
    shutil.copyfile(work,paths[0])
    with sqlite3.connect(work) as c:
        c.execute('delete from T where (id/95)%4=1')
        c.execute('update T set lane=lane || \'x\' where id%61=0')
        c.executemany('insert into T values (?,?,?)',(write_row(i,ps) for i in range(n,n+n//15)))
        c.commit()
    shutil.copyfile(work,paths[1])
    with sqlite3.connect(work) as c:
        free=c.execute('pragma freelist_count').fetchone()[0]
        for _ in range(min(free,640)):
            c.execute('pragma incremental_vacuum(1)').fetchall()
        c.commit()
    shutil.copyfile(work,paths[2])
    with sqlite3.connect(work) as c:
        c.execute('vacuum')
    shutil.copyfile(work,paths[3])
    work.unlink()
    return list(zip(names,paths))


def vi(n):
    out=bytearray()
    while n>=128:
        out.append((n&127)|128)
        n>>=7
    out.append(n)
    return out


def zig(n):
    return n*2 if n>=0 else -n*2-1


def read_vi(s, pos):
    acc=0
    shift=0
    while pos<len(s) and shift<=35:
        b=s[pos];pos+=1
        acc|=(b&127)<<shift
        if b<128:return acc,pos
        shift+=7
    raise AssertionError("incomplete pointer residual")


def unzig(n):
    return n//2 if not n&1 else -(n//2)-1


def u32(r,p):
    return int.from_bytes(r[p:p+4],'big')


def slots(p, pg, is_interior, mode):
    if mode==0 or not is_interior or pg==1:
        return []
    assert p[0] in (2,5), (pg,p[0])
    if mode==1:
        return [8]
    n=int.from_bytes(p[3:5],'big')
    assert 12+2*n<=len(p)
    s=[8]+[int.from_bytes(p[i:i+2],'big') for i in range(12,12+2*n,2)]
    assert len(set(s))==len(s) and all(j+4<=len(p) for j in s)
    return s


def representation(raw, ps, interior, mode):
    records={}; side=bytearray(); out=hashlib.sha256(); prefix=0; inner=0; ref_count=0
    for pg,a in enumerate(range(0,len(raw),ps),1):
        p=raw[a:a+ps]; assert len(p)==ps
        if pg>1 and p[0]==0:
            prefix+=1
            val=u32(p,0)
            body=p[4:]
            marker=len(side)
            side.extend(b'\x01'+vi(zig(val-pg-1)))
            delta,end=read_vi(side,marker+1)
            assert end==len(side)
            actual=(pg+1+unzig(delta)).to_bytes(4,'big')+body
        else:
            ptrs=slots(p,pg,pg in interior,mode)
            if ptrs:
                inner+=1
                v=bytearray(p)
                vals=[u32(v,at) for at in ptrs]
                for at in ptrs:
                    v[at:at+4]=b'\0'*4
                body=bytes(v)
                side.extend(b'\x02')
                at_side=len(side)
                for u in vals:
                    side.extend(vi(zig(u-pg)))
                # Re-derive pointer positions from canonical page bytes, not the input.
                redo=slots(body,pg,pg in interior,mode)
                assert redo==ptrs
                for at in redo:
                    q,at_side=read_vi(side,at_side)
                    v[at:at+4]=(pg+unzig(q)).to_bytes(4,'big')
                assert at_side==len(side)
                actual=bytes(v)
            else:
                body=p; side.append(0); actual=body
        assert p==actual
        key=hashlib.sha256(body).digest()
        if key not in records:
            records[key]=min(len(body),len(zlib.compress(body,1)))+46
        ref_count+=1
        # Pack ledger below charges a deterministic compressed copy of the exact
        # per-page reference/side stream; retained variants count it once per SHA.
        side.extend(key)
        out.update(actual)
    assert out.digest()==hashlib.sha256(raw).digest()
    return records,hashlib.sha256(side).hexdigest(),min(len(side),len(zlib.compress(side,1)))+46,prefix,inner,ref_count


for ps in (512,4096):
    states={name:[] for name,_ in MASKS}
    for name,f in fixtures(ps):
        with sqlite3.connect(f'file:{f}?mode=ro',uri=True) as c:
            assert c.execute('pragma integrity_check').fetchone()==('ok',)
            inner={p for p, in c.execute("select pageno from dbstat where pagetype='internal'")}
            free=c.execute('pragma freelist_count').fetchone()[0]
        raw=f.read_bytes()
        for mode_id,mode in MASKS:
            records,side_id,side,prefix,normal,refs=representation(raw,ps,inner,mode)
            states[mode_id].append((records,side_id,side))
            print(json.dumps(dict(kind='fixture',page_size=ps,state=name,arm=mode_id,sha=hashlib.sha256(raw).hexdigest(),free=free,bytes=len(raw),prefix=prefix,interior=len(inner),normalized=normal,refs=refs,compressed_recipe=side,record_bytes=sum(records.values()))))
    for mode,history in states.items():
        for n in (1,3,4):
            records={};side={}
            for ledger,sid,sc in history[-n:]:
                records.update(ledger);side[sid]=sc
            raw_cost=sum(records.values()); overhead=sum(side.values())
            print(json.dumps(dict(kind='retention',page_size=ps,arm=mode,keep=n,records=len(records),body=raw_cost,recipe=overhead,total=raw_cost+overhead,sqlite=sqlite3.sqlite_version)))
