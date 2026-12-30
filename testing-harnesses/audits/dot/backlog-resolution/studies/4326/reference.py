import pathlib,sys,json,struct,hashlib,datetime,math,calendar
sha=lambda b:hashlib.sha256(b).hexdigest()
table=[]
for i in range(256):
    x=i
    for j in range(8):x=(x>>1)^(0x82f63b78 if x&1 else 0)
    table.append(x)
def crc(b):
    c=0xffffffff
    for x in b:c=(c>>8)^table[(c^x)&255]
    return c^0xffffffff
def records(data):
    at=0
    while at<len(data):
        assert len(data)-at>=40 and data[at:at+3]==b'MS\x03'
        h=data[at:at+40];flags=h[3];nanos,year,doy,hour,minute,second,encoding=struct.unpack_from('<IHHBBBB',h,4)
        rate,n,expected,pub,sidlen,extra,payload=struct.unpack_from('<dIIBBHI',h,16)
        size=40+sidlen+extra+payload;assert size<=len(data)-at
        rec=data[at:at+size];assert crc(rec[:28]+b'\0'*4+rec[32:])==expected
        assert nanos<1000000000 and 1<=doy<=(366 if calendar.isleap(year) else 365) and hour<24 and minute<60 and second<=60
        assert math.isfinite(rate)
        sid=rec[40:40+sidlen].decode('ascii');assert sid and all(32<c<127 for c in rec[40:40+sidlen])
        hdr=rec[40+sidlen:40+sidlen+extra]
        if hdr:assert isinstance(json.loads(hdr),dict)
        body=rec[40+sidlen+extra:]
        info=dict(offset=at,size=size,recordSHA=sha(rec),flags=flags,nanos=nanos,year=year,doy=doy,hour=hour,minute=minute,second=second,encoding=encoding,rate=rate,rateBits=h[16:24].hex(),samples=n,crc=expected,pub=pub,sid=sid,sidBytes=sidlen,extraOffset=at+40+sidlen,extraBytes=extra,extraSHA=sha(hdr),payloadOffset=at+40+sidlen+extra,payloadBytes=payload,payloadSHA=sha(body))
        yield info,hdr,body;at+=size
    assert at==len(data)
def main():
    base=pathlib.Path(sys.argv[1]);rows=[]
    for d in [base,base/'libmseed']:
        for p in sorted(d.glob('*.mseed3')):
            data=p.read_bytes();rs=[];js=p.with_suffix('.json')
            oracle=json.loads(js.read_text()) if js.is_file() else None
            for i,(r,h,b) in enumerate(records(data)):
                if oracle is not None:
                    q=oracle[i];assert r['sid']==q['SID'] and r['size']==q['RecordLength'] and r['flags']==q['Flags']['RawUInt8'] and r['encoding']==q['EncodingFormat'] and r['samples']==q['SampleCount'] and r['crc']==int(q['CRC'],16) and r['pub']==q['PublicationVersion'] and r['extraBytes']==q['ExtraLength'] and r['payloadBytes']==q['DataLength'] and (r['rate'] if r['rate']>=0 else -1/r['rate'])==q['SampleRate']
                    date=datetime.date(r['year'],1,1)+datetime.timedelta(days=r['doy']-1)
                    ts=f"{date.isoformat()}T{r['hour']:02}:{r['minute']:02}:{r['second']:02}.{r['nanos']:09}Z"
                    assert ts==q['StartTime'],(ts,q['StartTime'])
                    if h:assert json.loads(h)==q['ExtraHeaders']
                    # Plain forms: JSON numbers are checked by re-encoding the
                    # actual wire format, not by publishing source data.
                    if r['encoding'] in (1,3,4,5):
                        fmt={1:'h',3:'i',4:'f',5:'d'}[r['encoding']]
                        assert struct.pack('<'+fmt*len(q['Data']),*q['Data'])==b
                    if r['encoding']==0 and b:assert q['Data'].encode()==b
                rs.append(r)
            if oracle is not None:assert len(rs)==len(oracle)
            rows.append(dict(file=str(p.relative_to(base)),sourceSHA=sha(data),bytes=len(data),officialJSON=oracle is not None,records=rs))
    print(json.dumps(dict(rows=rows,files=len(rows),records=sum(len(r['records']) for r in rows),bytes=sum(r['bytes'] for r in rows),samples=sum(x['samples'] for r in rows for x in r['records'])),separators=(',',':')))
if __name__=='__main__':main()
