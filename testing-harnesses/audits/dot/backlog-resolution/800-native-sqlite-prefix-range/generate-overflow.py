from pathlib import Path
import sqlite3,hashlib,json,sys
w=Path(sys.argv[1]);dest=Path(sys.argv[2]);dest.mkdir(exist_ok=True)
inputs=[w/'wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt',w/'ingest84/corpus/real-cldr-crd-concat']
receipts=[]
for ps in (4096,16384):
    for fi,f in enumerate(inputs):
        data=f.read_bytes()
        p=dest/f'overflow-{ps}-{fi}.sqlite'
        if p.exists():raise ValueError("fixture exists")
        db=sqlite3.connect(p)
        db.execute(f'PRAGMA page_size={ps}')
        db.execute('PRAGMA journal_mode=DELETE')
        db.execute('CREATE TABLE docs(id INTEGER PRIMARY KEY, label TEXT, payload BLOB)')
        for i in range(40):
            n=ps*(3+i%4)+137;at=i*131071%(len(data)-n)
            db.execute('INSERT INTO docs VALUES(?,?,?)',(i,f'doc-{i}',data[at:at+n]))
        db.commit()
        # Keep true overflow pages in a committed DB, plus distinct freelist/overwrite geometry.
        if fi:
            db.execute('DELETE FROM docs WHERE id%7=0')
            for i in range(2,40,7):
                n=ps*5+701;at=(i*72473+511)%(len(data)-n)
                db.execute('UPDATE docs SET payload=? WHERE id=?',(data[at:at+n],i))
            db.commit()
        integrity=db.execute('PRAGMA integrity_check').fetchall()
        row_count=db.execute('SELECT COUNT(*) FROM docs').fetchone()[0]
        actual=db.execute('PRAGMA page_size').fetchone()[0]
        db.close(); raw=p.read_bytes()
        split=sum(raw[i]==0 for i in range(ps,len(raw)-ps+1,ps))
        assert integrity==[('ok',)] and actual==ps and split>0
        receipts.append(dict(path=str(p),input=f.name,input_sha256=hashlib.sha256(data).hexdigest(),size=len(raw),sha256=hashlib.sha256(raw).hexdigest(),page_size=ps,split_pages=split,rows=row_count,integrity=integrity))
print(json.dumps(receipts,indent=2))
