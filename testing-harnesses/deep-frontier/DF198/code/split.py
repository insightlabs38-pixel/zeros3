import json,os,sys
d=os.path.abspath(sys.argv[1]); ix=json.load(open(d+'/index.json'))
for m in ix['manifests']:
    t=m['annotations']['org.opencontainers.image.ref.name']; o=d+'.t/'+t; os.makedirs(o,exist_ok=True)
    if not os.path.lexists(o+'/blobs'): os.symlink(d+'/blobs',o+'/blobs')
    json.dump({"schemaVersion":2,"manifests":[m]},open(o+'/index.json','w')); open(o+'/oci-layout','w').write('{"imageLayoutVersion":"1.0.0"}')
    print(t)
