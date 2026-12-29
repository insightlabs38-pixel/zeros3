import hashlib,json,pathlib,struct,subprocess,sys
base=pathlib.Path(sys.argv[1]);study=pathlib.Path(__file__).resolve().parents[1];sys.path.insert(0,str(study/'3751'));from reference import encode,decode,MAX
dest=base/'zs-mumbling-max3856';dest.mkdir(exist_ok=True);h=lambda b:hashlib.sha256(b).hexdigest();rows=[]
for name,pos in [('dense-all-max-wide',range(0,MAX,2)),('dense-interleaved-max-wide',(i for i in range(0,MAX,2) if i//256%2==0 or i>=MAX-256))]:
 p=list(pos);wire=encode(p);assert len(wire)>131000 and decode(wire)==p;root=dest/name;root.mkdir(exist_ok=True);raw=struct.pack('<%dI'%len(p),*p);(root/'positions.bin').write_bytes(raw);(root/'reference.bin').write_bytes(wire);(root/'limit.txt').write_text(str(MAX)+'\n');rows.append(dict(name=name,cardinality=len(p),position_sha=h(raw),reference_sha=h(wire),reference_bytes=len(wire)))
(dest/'cases.txt').write_text('\n'.join(r['name'] for r in rows)+'\n');classes=base/'zs-mumbling3751-classes'
if not (classes/'org/apache/iceberg/mumbling/Harness.class').exists():subprocess.check_call(['bash',str(study/'3751/compile.sh'),str(classes)])
r=subprocess.check_output(['java','-cp',str(classes),'org.apache.iceberg.mumbling.Harness',str(dest)],text=True);assert r.count('exactWire=true')==len(rows)
for row in rows:assert h((dest/row['name']/'official.bin').read_bytes())==row['reference_sha']
print(json.dumps(rows,sort_keys=True,indent=2))
