import hashlib,json,pathlib,struct,subprocess,sys
base=pathlib.Path(sys.argv[1]);study=pathlib.Path(__file__).resolve().parents[1]
sys.path.insert(0,str(study/'3751'));from reference import encode,decode,MAX
dest=base/'zs-mumbling-offset3829';dest.mkdir(exist_ok=True)
sha=lambda b:hashlib.sha256(b).hexdigest()
rows=[]
for name,lo,hi in [('dense-low-wide-wire',0,524288),('dense-high-wide-wire',MAX-524288,MAX)]:
    p=list(range(lo,hi));wire=encode(p);assert len(wire)>65535 and decode(wire)==p
    root=dest/name;root.mkdir(exist_ok=True)
    raw=struct.pack('<%dI'%len(p),*p);(root/'positions.bin').write_bytes(raw);(root/'reference.bin').write_bytes(wire);(root/'limit.txt').write_text(str(hi)+'\n')
    rows.append(dict(name=name,cardinality=len(p),position_sha=sha(raw),reference_sha=sha(wire),reference_bytes=len(wire)))
(dest/'cases.txt').write_text('\n'.join(r['name'] for r in rows)+'\n')
classes=base/'zs-mumbling3751-classes'
if not (classes/'org/apache/iceberg/mumbling/Harness.class').exists():subprocess.check_call(['bash',str(study/'3751/compile.sh'),str(classes)])
r=subprocess.check_output(['java','-cp',str(classes),'org.apache.iceberg.mumbling.Harness',str(dest)],text=True)
assert r.count('exactWire=true')==len(rows)
for row in rows:
    b=(dest/row['name']/'official.bin').read_bytes();assert sha(b)==row['reference_sha']
print(json.dumps(rows,sort_keys=True,indent=2))
