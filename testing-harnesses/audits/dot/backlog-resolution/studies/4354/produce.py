import pathlib,sys,json,hashlib,struct
import pymseed,numpy as np
src=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True)
sha=lambda b:hashlib.sha256(b).hexdigest()
source=src.read_bytes();expected='3e75184045676d1542815606890d67b4855dd69d1180c0fb86b4910aecf2f972';assert sha(source)==expected
buffers={11:bytearray(),3:bytearray()};records=[];allraw=hashlib.sha256();seen=0
with pymseed.MS3RecordReader(src,unpack_data=True) as reader:
 for e in reader:
    values=e.np_datasamples.astype('<i4').copy();n=e.samplecnt;assert len(values)==n
    raw=values.tobytes();allraw.update(raw);seen+=n
    q=dict(sourceRecord=e.reclen,sourceSID=e.sourceid,sourceEpochNS=e.starttime,rate=e.samprate,samples=n,rawSHA=sha(raw),outputs={})
    for enc in (11,3):
        t=pymseed.MS3Record();t.sourceid=e.sourceid;t.starttime=e.starttime;t.samprate=e.samprate;t.formatversion=3;t.reclen=4096;t.encoding=enc;t.pubversion=e.pubversion;t.flags=e.flags
        if e.extra:t.extra=e.extra
        b=b''.join(t.generate(values,'i'))
        assert b[:3]==b'MS\x03';q['outputs'][enc]=dict(offset=len(buffers[enc]),bytes=len(b),sha256=sha(b));buffers[enc]+=b
    records.append(q)
files=[]
for enc,b in buffers.items():
 p=out/f'field-v3-encoding{enc}.mseed3';p.write_bytes(b);total=0;h=hashlib.sha256();count=0
 with pymseed.MS3RecordReader(p,unpack_data=True,validate_crc=True) as reader:
    for x in reader:
        q=records[count]
        assert x.sourceid==q['sourceSID'] and x.starttime==q['sourceEpochNS'] and x.samprate==q['rate'] and x.samplecnt==q['samples']
        raw=x.np_datasamples.astype('<i4').tobytes();assert sha(raw)==q['rawSHA'];h.update(raw);count+=1;total+=x.samplecnt
 assert count==len(records) and total==seen and h.hexdigest()==allraw.hexdigest()
 files.append(dict(file=p.name,encoding=enc,bytes=len(b),sha256=sha(b),records=count,samples=total))
print(json.dumps(dict(sourceSHA=expected,rawSHA=allraw.hexdigest(),samples=seen,records=len(records),files=files,recordProof=records),separators=(',',':')))
