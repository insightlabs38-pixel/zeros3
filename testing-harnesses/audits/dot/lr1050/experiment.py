"""Exact experimental encoding of synthetic, closed SQLite databases."""
import hashlib, json, random, sqlite3, struct, tempfile, zlib
from pathlib import Path

def pages_and_roles(raw):
    assert raw[:16] == b"SQLite format 3\x00"
    p=int.from_bytes(raw[16:18],"big");p=65536 if p==1 else p
    assert p in (4096,16384) and len(raw)%p==0
    pages=[raw[i:i+p] for i in range(0,len(raw),p)]
    head,n=struct.unpack_from(">II",raw,32)
    trunk=set();leaf=set()
    while head:
        assert 1<head<=len(pages) and head not in trunk|leaf
        trunk.add(head)
        head_next,count=struct.unpack_from(">II",pages[head-1])
        assert count<=(p-raw[20])//4-2
        for j in range(count):
            q=struct.unpack_from(">I",pages[head-1],8+4*j)[0]
            assert 1<q<=len(pages) and q not in trunk|leaf
            leaf.add(q)
        head=head_next
    assert len(trunk)+len(leaf)==n
    return p,pages,trunk,leaf

def query_sig(conn):
    digest=hashlib.sha256()
    for row in conn.execute("SELECT id, n, value FROM samples ORDER BY id"):
        digest.update(struct.pack(">Q",row[0]))
        digest.update(row[1].encode());digest.update(row[2])
    return digest.hexdigest()

def fixtures(root,size,security,shape):
    f=root/"test.db"
    conn=sqlite3.connect(f)
    conn.execute(f"PRAGMA page_size={size}")
    conn.execute("PRAGMA auto_vacuum=NONE")
    conn.execute(f"PRAGMA secure_delete={security}")
    assert conn.execute("PRAGMA journal_mode=DELETE").fetchone()[0]=="delete"
    conn.execute("CREATE TABLE samples(id INTEGER PRIMARY KEY,n TEXT NOT NULL,value BLOB NOT NULL)")
    conn.execute("CREATE INDEX names ON samples(n)")
    rng=random.Random(1050+size)
    n=1700
    def rows(a,b):
        for i in range(a,b):
            noise=rng.randbytes(1173) if shape=="random" else ((f"record-{i%17}|"*140).encode()[:1173])
            yield i,f"prefix-{i//31:04d}/entry-{i:06d}",noise
    conn.executemany("INSERT INTO samples VALUES(?,?,?)",rows(1,n+1))
    def capture(name):
        conn.commit()
        raw=f.read_bytes()
        p,pg,t,l=pages_and_roles(raw)
        assert (len(pg),len(t)+len(l))==tuple(conn.execute(s).fetchone()[0] for s in ("PRAGMA page_count","PRAGMA freelist_count"))
        return name,raw,query_sig(conn)
    shots=[capture("initial")]
    conn.execute("DELETE FROM samples WHERE id BETWEEN ? AND ?",(n//4,n*3//4))
    shots.append(capture("deleted"))
    conn.executemany("INSERT INTO samples VALUES(?,?,?)",rows(n+1,n+1+n//8))
    shots.append(capture("refilled"))
    conn.execute("DELETE FROM samples WHERE id>?",(n*9//10,))
    shots.append(capture("deeper-delete"))
    conn.execute("VACUUM")
    shots.append(capture("vacuum"))
    conn.close()
    return shots

def encode(raw, mode):
    p,pages,trunk,leaf=pages_and_roles(raw)
    stride=32768//p
    blocks=[];lookup={};ids={}
    for lo in range(0,len(pages),stride):
        indices=list(range(lo+1,min(lo+stride,len(pages))+1))
        free=[i for i in indices if i in leaf]
        other=[i for i in indices if i not in leaf]
        groups=([indices] if mode=="physical" else [[i] for i in indices] if mode=="page" else
                [other]+([[i] for i in free] if mode=="split_leaf" else [free]))
        for g in groups:
            if not g: continue
            original=b"".join(pages[i-1] for i in g)
            zipped=zlib.compress(original,6)
            content=(b"z"+zipped) if len(zipped)<len(original) else b"r"+original
            h=hashlib.sha256(content).hexdigest()
            if h in ids:assert ids[h]==content
            ids[h]=content
            for width,i in enumerate(g):
                assert i not in lookup
                lookup[i]=(len(blocks),width)
            blocks.append((h,content))
    assert len(lookup)==len(pages)
    expanded=[]
    for _,x in blocks:
        expanded.append(zlib.decompress(x[1:]) if x[:1]==b"z" else x[1:])
    decoded=b"".join(expanded[b][s*p:s*p+p] for b,s in (lookup[i+1] for i in range(len(pages))))
    assert decoded==raw
    live=[i for i in lookup if i not in trunk|leaf]
    rng=random.Random(1400+len(live))
    pick=rng.sample(live,min(len(live),256))
    cold=sum(len(blocks[lookup[i][0]][1]) for i in pick)
    shared=sum(len(blocks[j][1]) for j in {lookup[i][0] for i in pick})
    # SHA-sized directory reference per extent, plus 4 bytes for each
    # physical page's extent/slot in role-split modes only.
    index=64+32*len(blocks)+(4*len(pages) if mode in ("split_leaf","split_group") else 0)
    return decoded,ids,{"pages":len(pages),"leaves":len(leaf),"trunks":len(trunk),"index":index,"stored_per_root":sum(map(len,ids.values()))+index,"cold_for_page_panel":cold,"shared_for_page_panel":shared,"sample":len(pick)}

def run():
    out={"sqlite":sqlite3.sqlite_version,"panels":[]}
    for size in (4096,16384):
        for secure in ("OFF","ON"):
            for shape in ("random","text"):
                with tempfile.TemporaryDirectory(prefix="zeros3-free-") as temp:
                    root=Path(temp)
                    states=fixtures(root,size,secure,shape)
                    for mode in ("physical","page","split_leaf","split_group"):
                        pool={};row=[]
                        for name,raw,sig in states:
                            decoded,unique,stats=encode(raw,mode)
                            dest=root/"restored.db";dest.write_bytes(decoded)
                            check=sqlite3.connect(f"file:{dest}?mode=ro",uri=True)
                            assert check.execute("PRAGMA integrity_check").fetchone()==("ok",)
                            assert query_sig(check)==sig
                            check.close();dest.unlink()
                            for k,v in unique.items():
                                if k in pool:assert pool[k]==v
                                pool[k]=v
                            row.append({"stage":name,**stats})
                        retained=sum(map(len,pool.values()))+sum(x["index"] for x in row)
                        out["panels"].append({"page":size,"secure":secure,"corpus":shape,"mode":mode,"retained":retained,"states":row})
    print(json.dumps(out,indent=2))
if __name__=="__main__":run()
