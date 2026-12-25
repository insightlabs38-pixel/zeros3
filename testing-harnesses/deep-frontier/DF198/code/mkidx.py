import json,sys,os
d=sys.argv[1]; ms=[]; seen={}
for l in open(d+'/images.jsonl'):
    r=json.loads(l); seen[r['tag']]=r
for r in seen.values():
    p=d+'/blobs/sha256/'+r['manifest'][7:]; b=open(p,'rb').read(); j=json.loads(b)
    ms.append({"mediaType":j.get("mediaType","application/vnd.oci.image.manifest.v1+json"),"digest":r['manifest'],"size":len(b),"annotations":{"org.opencontainers.image.ref.name":r['tag']}})
json.dump({"schemaVersion":2,"manifests":ms},open(d+'/index.json','w')); open(d+'/oci-layout','w').write('{"imageLayoutVersion":"1.0.0"}')
