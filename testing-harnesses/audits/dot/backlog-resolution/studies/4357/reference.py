"""Real source exact compressed spans, no inferred codec equivalence."""
import pathlib,sys,json,hashlib,collections
sha=lambda b:hashlib.sha256(b).hexdigest()
v2=pathlib.Path(sys.argv[1]);v3=pathlib.Path(sys.argv[2]);p=json.loads(pathlib.Path(sys.argv[3]).read_text())['rows'][0];q=next(f for f in json.loads(pathlib.Path(sys.argv[4]).read_text())['rows'] if 'encoding11' in f['file'])
a=(v2/p['file']).read_bytes();b=(v3/q['file']).read_bytes();assert sha(a)==p['sourceSHA'] and sha(b)==q['sourceSHA'];rows=[]
for i,(r,s) in enumerate(zip(p['records'],q['records'])):
    assert r['samples']==s['samples'] and r['encoding']==s['encoding']==11 and r['sid']==s['sid']
    at=r['offset']+r['dataOffset'];old=a[at:r['offset']+r['size']];new=b[s['payloadOffset']:s['payloadOffset']+s['payloadBytes']]
    assert sha(old)==r['payloadSHA'] and sha(new)==s['payloadSHA']
    exact=old==new;prefix=old.startswith(new);common=0
    for x,y in zip(old,new):
        if x!=y:break
        common+=1
    # Differing same-width frames remain opaque; count only exact full blocks.
    equalFrames=sum(old[j:j+64]==new[j:j+64] for j in range(0,min(len(old),len(new)),64))
    rows.append(dict(record=i,sourceOffset=at,sourceBytes=len(old),targetOffset=s['payloadOffset'],targetBytes=len(new),sourceSHA=sha(old),targetSHA=sha(new),exact=exact,prefix=prefix,commonPrefix=common,equalFrames=equalFrames))
print(json.dumps(dict(rows=rows,records=len(rows),exact=sum(r['exact'] for r in rows),prefix=sum(r['prefix'] for r in rows),targetBytes=sum(r['targetBytes'] for r in rows),directReferencedBytes=sum(r['targetBytes'] for r in rows if r['prefix']),equalFrames=sum(r['equalFrames'] for r in rows)),separators=(',',':')))
