from pathlib import Path
import hashlib,json,sys,subprocess
root=Path(sys.argv[1]);out=Path(sys.argv[2]);oracle=sys.argv[3];out.mkdir(parents=True,exist_ok=True)
go=(root/"wholetrace47/corpus/8ac0aa78d7a14b41367e2120a29530ae62e2fdc3.go.txt").read_bytes()
cldr=(root/"ingest84/corpus/real-cldr-crd-concat").read_bytes()
first=go[:1<<20];d1=go[:256<<10];d2=cldr[:256<<10]
fixtures={"plain":go[1<<20:3<<20],"far":first+cldr[:17<<20]+first,
          "shared":d1[65536:196608]+go[1<<20:(1<<20)+65536],
          "multi":d1[65536:196608]+d2[65536:196608]+go[1<<20:(1<<20)+65536],
          "dict1":d1,"dict2":d2}
for k,v in fixtures.items():(out/(k+".bin")).write_bytes(v)
cases=[("plain","plain","-","-"),("ordinary-far","far","-","-"),("large-far","far","-","-"),("ordinary-shared","shared","-","-"),("shared","shared","dict1","-"),("ordinary-multi","multi","-","-"),("multi","multi","dict1","dict2")]
receipts=[]
for name,inp,a,b in cases:
 mode="large" if name=="large-far" else "ordinary"
 aspath=lambda x:"-" if x=="-" else str(out/(x+".bin"))
 raw=out/(inp+".bin");encoded=out/(name+".br")
 r=subprocess.check_output([oracle,mode,str(raw),aspath(a),aspath(b),str(encoded)],text=True)
 receipts.append(dict(name=name,input=raw.name,output=encoded.name,extension=name in ("large-far","shared","multi"),encoded_sha=hashlib.sha256(encoded.read_bytes()).hexdigest(),raw_sha=hashlib.sha256(raw.read_bytes()).hexdigest(),dictionary1=a,dictionary2=b,oracle=r.strip()))
print(json.dumps(receipts,indent=2))
