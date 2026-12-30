import pathlib,sys,json,hashlib,struct,importlib.util
import numpy as np,pymseed
root=pathlib.Path(__file__).parents[1];spec=importlib.util.spec_from_file_location('physical',root/'4326/reference.py');p=importlib.util.module_from_spec(spec);spec.loader.exec_module(p)
from steim_reference import decode
sha=lambda b:hashlib.sha256(b).hexdigest()
def main():
    base=pathlib.Path(sys.argv[1]);data=json.loads(pathlib.Path(sys.argv[2]).read_text());rows=[]
    for f in data['rows']:
        src=base/f['file'];original=src.read_bytes();assert sha(original)==f['sourceSHA']
        actual=list(p.records(original));oracle=json.loads(src.with_suffix('.json').read_text()) if src.with_suffix('.json').is_file() else None
        results=[]
        with pymseed.MS3RecordReader(src,unpack_data=True,validate_crc=True) as reader:
            for i,e in enumerate(reader):
                r,h,b=actual[i];assert e.reclen==r['size'] and e.sourceid==r['sid'] and e.samplecnt==r['samples'] and e.encoding==r['encoding'] and e.crc==r['crc'] and e.samprate_raw==r['rate'] and e.extralength==r['extraBytes'] and e.datalength==r['payloadBytes'] and e.pubversion==r['pub']
                enc=r['encoding'];n=r['samples'];stats=None;raw=None
                if enc in (10,11):
                    a,stats=decode(b,n,enc);raw=struct.pack('<'+'i'*len(a),*a)
                    assert raw==e.np_datasamples.astype('<i4').tobytes(),(f['file'],i)
                    if oracle:assert a==oracle[i]['Data']
                elif enc in (1,3,4,5) and n:
                    fmt={1:'<i2',3:'<i4',4:'<f4',5:'<f8'}[enc];arr=np.frombuffer(b,dtype=fmt)
                    assert len(arr)==n
                    target='<i4' if enc in (1,3) else fmt;raw=arr.astype(target).tobytes();assert raw==e.np_datasamples.astype(target).tobytes()
                elif enc==0:
                    raw=b;assert n==len(b)
                    # Header-only/text are physically preserved; no text values emitted.
                else:raise ValueError(('unexpected test encoding',enc,n))
                results.append(dict(record=i,encoding=enc,samples=n,payloadSHA=r['payloadSHA'],storedWordSHA=sha(raw),storedWordBytes=len(raw),stats=stats))
        assert len(results)==len(actual)
        rows.append(dict(file=f['file'],sourceSHA=f['sourceSHA'],records=results))
    print(json.dumps(dict(rows=rows,files=len(rows),records=sum(len(r['records']) for r in rows),samples=sum(x['samples'] for r in rows for x in r['records'])),separators=(',',':')))
if __name__=='__main__':main()
