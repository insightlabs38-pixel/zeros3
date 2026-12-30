import pathlib,sys,json,hashlib,urllib.request
p=pathlib.Path(sys.argv[1]);p.mkdir(exist_ok=True);root=pathlib.Path(__file__).parent
for tag,repo,path,dirname in [('source','FDSN/miniSEED3','reference-data',''),('libsource','EarthScope/libmseed','test/data','libmseed')]:
    src=json.loads((root/'out'/f'{tag}.json').read_text());d=p/dirname;d.mkdir(exist_ok=True)
    for r in src['items']:
        q=d/r['file']
        if not q.is_file():
            url=f"https://raw.githubusercontent.com/{repo}/{src['ref']}/{path}/{r['file']}"
            q.write_bytes(urllib.request.urlopen(url,timeout=30).read())
        b=q.read_bytes()
        assert len(b)==r['size'] and hashlib.sha256(b).hexdigest()==r['sha'] and hashlib.sha1(b'blob '+str(len(b)).encode()+b'\0'+b).hexdigest()==r['blob']
print('verified pin manifests: FDSN and EarthScope')
