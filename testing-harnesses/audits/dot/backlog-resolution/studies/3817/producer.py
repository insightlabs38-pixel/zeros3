"""One actual NAR split into multiple official XZ members, not concatenated NARs."""
import hashlib,json,pathlib,subprocess,sys
base=pathlib.Path(sys.argv[1]);dest=base/'zs-nar-concat3817';dest.mkdir(exist_ok=True)
study=pathlib.Path(__file__).resolve().parents[1]
source=json.load(open(study/'3559/out/result.json'));sha=lambda x:hashlib.sha256(x).hexdigest()
rows=[]
for r in (source[0],source[3]):
    wire=pathlib.Path(r['path']).read_bytes()
    raw=subprocess.check_output(['xz','-dc'],input=wire)
    assert len(raw)==r['raw'] and sha(raw)==r['raw_sha'] and sha(wire)==r['wire_sha']
    rows.append(dict(source=r['name'],profile='single',path=r['path'],raw=len(raw),raw_sha=sha(raw),wire=len(wire),wire_sha=sha(wire),members=1))
    cuts=[0,7,131071,len(raw)//2+3,len(raw)-31,len(raw)]
    parts=[];checks=['crc32','none','sha256','crc64','crc32']
    empty=subprocess.check_output(['xz','-c','--threads=1','--check=crc64','--lzma2=dict=64KiB'],input=b'')
    for i,(a,b) in enumerate(zip(cuts,cuts[1:])):
        part=subprocess.check_output(['xz','-c','--threads=1','--block-size=4MiB','--check='+checks[i],'--lzma2=dict=64KiB'],input=raw[a:b])
        assert subprocess.check_output(['xz','-dc'],input=part)==raw[a:b]
        parts.append(part+b'\0'*(4*(i%3)))
    candidate=empty+b'\0'*4+b''.join(parts[:2])+empty+b'\0'*8+b''.join(parts[2:])+empty
    assert subprocess.check_output(['xz','-dc'],input=candidate)==raw
    p=dest/(r['name']+'-mixed.xz');p.write_bytes(candidate)
    rows.append(dict(source=r['name'],profile='mixed',path=str(p),raw=len(raw),raw_sha=sha(raw),wire=len(candidate),wire_sha=sha(candidate),members=8))
print(json.dumps(rows,indent=2))
