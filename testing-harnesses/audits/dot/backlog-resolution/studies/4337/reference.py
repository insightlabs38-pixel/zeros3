import pathlib,sys,json,struct,hashlib,datetime,calendar,fractions
import pymseed
sha=lambda b:hashlib.sha256(b).hexdigest()
epoch=datetime.date(1970,1,1).toordinal()
def parse(rec,order):
    assert len(rec)>=48 and all(c in b'0123456789 ' for c in rec[:6]) and rec[6] in b'DRQM' and rec[7] in (0,32)
    y,d,h,m,s,unused,frac,n,factor,mul=struct.unpack_from(order+'HHBBBBHHhh',rec,20)
    assert 1<=y<=9999 and 1<=d<=(366 if calendar.isleap(y) else 365) and h<=23 and m<=59 and s<=60 and frac<10000
    act,io,q,nb=rec[36:40];correction,data,first=struct.unpack_from(order+'iHH',rec,40)
    assert data==0 and n==0 or 48<=data<=len(rec)
    boundary=data or len(rec);next_at=first;blocks=[];seen=set();recordLen=None;encoding=None;payloadOrder=None;micro=0;rateOverride=None;frames=None
    while next_at:
        assert 48<=next_at<=boundary-4 and next_at not in seen and len(blocks)<255
        seen.add(next_at);typ,after=struct.unpack_from(order+'HH',rec,next_at)
        assert after==0 or next_at+4<=after<=boundary-4
        upper=after or boundary
        blocks.append(dict(type=typ,offset=next_at,next=after,span=upper-next_at,sha=sha(rec[next_at:upper])))
        if typ==1000:
            assert recordLen is None and upper-next_at>=8
            encoding,payloadOrder,exp,reserved=rec[next_at+4:next_at+8];assert payloadOrder in (0,1) and 7<=exp<=30
            recordLen=1<<exp
        if typ==1001:
            assert upper-next_at>=8;micro=struct.unpack_from('b',rec,next_at+5)[0];frames=rec[next_at+7]
        if typ==100:
            assert upper-next_at>=12;rateOverride=struct.unpack_from(order+'f',rec,next_at+4)[0]
        next_at=after
    assert len(blocks)==nb and (recordLen is None or recordLen==len(rec))
    chars=lambda a,b:rec[a:b].decode('ascii').strip()
    net,station,loc,chan=chars(18,20),chars(8,13),chars(13,15),chars(15,18)
    assert len(chan)==3
    sid='FDSN:'+'_'.join([net,station,loc,*chan])
    ts=None
    if s<60:
        days=datetime.date(y,1,1).toordinal()+d-1-epoch
        ts=((days*86400+h*3600+m*60+s)*1000000000+frac*100000+micro*1000+(0 if act&2 else correction*100000))
    if factor and mul:
        a=fractions.Fraction(factor) if factor>0 else fractions.Fraction(-1,factor)
        b=fractions.Fraction(mul) if mul>0 else fractions.Fraction(-1,mul)
        rate=float(a*b)
    else:rate=0.0
    if rateOverride is not None:rate=rateOverride
    return dict(headerOrder=order,recordLen=recordLen,encoding=encoding,payloadOrder=payloadOrder,recordSHA=sha(rec),size=len(rec),dataOffset=data,payloadBytes=len(rec)-data if data else 0,payloadSHA=sha(rec[data:] if data else b''),year=y,doy=d,hour=h,minute=m,second=s,fraction=frac,samples=n,factor=factor,multiplier=mul,activity=act,clockIO=io,quality=q,correction=correction,micro=micro,frameCount=frames,rate=rate,epochNS=ts,sid=sid,blockettes=blocks)
def main():
 base=pathlib.Path(sys.argv[1]);rows=[]
 for f in sorted(base.glob('*.mseed2')):
    src=f.read_bytes();offset=0;rs=[]
    with pymseed.MS3RecordReader(f,unpack_data=False,validate_crc=True) as reader:
        for e in reader:
            rec=src[offset:offset+e.reclen];assert len(rec)==e.reclen
            candidates=[]
            for order in ('>','<'):
                try:candidates.append(parse(rec,order))
                except (AssertionError,ValueError,UnicodeError,struct.error):pass
            exact=[r for r in candidates if r['sid']==e.sourceid and r['samples']==e.samplecnt and (r['encoding'] is None or r['encoding']==e.encoding) and (r['epochNS'] is None or r['epochNS']==e.starttime) and r['rate']==e.samprate]
            if len(exact)!=1:
                rs.append(dict(offset=offset,size=e.reclen,recordSHA=sha(rec),status='held physical interpretation',candidates=candidates,externalSID=e.sourceid,externalSamples=e.samplecnt,externalEncoding=e.encoding,externalEpochNS=e.starttime,externalRate=e.samprate));offset+=e.reclen;continue
            r=exact[0];r['offset']=offset;r['status']='explicit blockette1000' if r['recordLen'] is not None else 'external declared extent only';rs.append(r);offset+=e.reclen
    assert offset==len(src),(f.name,offset,len(src))
    rows.append(dict(file=f.name,sourceSHA=sha(src),size=len(src),records=rs))
 print(json.dumps(dict(rows=rows,files=len(rows),records=sum(len(f['records']) for f in rows),bytes=sum(f['size'] for f in rows)),separators=(',',':')))
if __name__=='__main__':main()
