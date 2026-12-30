"""Actual miniSEED2/3 pair semantics: values and nominal times separate."""
import pathlib,sys,json,struct,hashlib,collections,fractions
import pymseed
F=fractions.Fraction;sha=lambda b:hashlib.sha256(b).hexdigest()
def streams(path):
    groups=collections.defaultdict(list)
    with pymseed.MS3RecordReader(path,unpack_data=True,validate_crc=True) as reader:
        offset=0
        for e in reader:
            dtype={'i':'<i4','f':'<f4','d':'<f8'}.get(e.sampletype)
            if dtype is not None and e.samplecnt:
                value=e.np_datasamples.astype(dtype).tobytes();assert len(value)==e.numsamples*int(dtype[-1])
                period=F(1000000000,1)/F.from_float(e.samprate) if e.samprate>0 else None
                groups[(e.sourceid,dtype)].append(dict(offset=offset,size=e.reclen,n=e.samplecnt,start=e.starttime,period=period,values=value,encoding=e.encoding))
            offset+=e.reclen
    assert offset==path.stat().st_size
    return groups
def nominal(group):
    result=[]
    for r in group:
        if r['period'] is None:return None
        result.extend(F(r['start'])+r['period']*i for i in range(r['n']))
    return result
def main():
    v2=pathlib.Path(sys.argv[1]);v3=pathlib.Path(sys.argv[2])/'libmseed';rows=[]
    for a in sorted(v2.glob('*.mseed2')):
        b=v3/(a.stem+'.mseed3')
        if not b.is_file():continue
        x,y=streams(a),streams(b);series=[]
        for k in sorted(set(x)|set(y)):
            u,v=x.get(k,[]),y.get(k,[]);us=sorted(u,key=lambda r:(r['start'],r['offset']));vs=sorted(v,key=lambda r:(r['start'],r['offset']))
            rawA=b''.join(r['values'] for r in u);rawB=b''.join(r['values'] for r in v);sortedA=b''.join(r['values'] for r in us);sortedB=b''.join(r['values'] for r in vs)
            tA,tB=nominal(us),nominal(vs);timing=None
            if tA is not None and tB is not None and len(tA)==len(tB):
                diffs=[abs(a-b) for a,b in zip(tA,tB)]
                timing=dict(exact=sum(d==0 for d in diffs),different=sum(d!=0 for d in diffs),maxDeltaNS=str(max(diffs,default=0)))
            series.append(dict(sid=k[0],dtype=k[1],v2Records=len(u),v3Records=len(v),v2Samples=sum(r['n'] for r in u),v3Samples=sum(r['n'] for r in v),enc2=sorted(set(r['encoding'] for r in u)),enc3=sorted(set(r['encoding'] for r in v)),v2WordSHA=sha(rawA),v3WordSHA=sha(rawB),fileOrderEqual=rawA==rawB,chronologicalEqual=sortedA==sortedB,timing=timing))
        rows.append(dict(pair=a.stem,v2SHA=sha(a.read_bytes()),v3SHA=sha(b.read_bytes()),v2Bytes=a.stat().st_size,v3Bytes=b.stat().st_size,series=series))
    print(json.dumps(dict(rows=rows,pairs=len(rows),series=sum(len(r['series']) for r in rows),exactValueSeries=sum(s['fileOrderEqual'] for r in rows for s in r['series']),exactChronologicalSeries=sum(s['chronologicalEqual'] for r in rows for s in r['series'])),separators=(',',':')))
if __name__=='__main__':main()
