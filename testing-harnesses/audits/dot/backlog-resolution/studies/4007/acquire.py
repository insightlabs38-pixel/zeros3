import json,hashlib,pathlib,sys,urllib.request
root=pathlib.Path(sys.argv[1]);root.mkdir(parents=True,exist_ok=True)
commit='b16842897e23167e63bd52f87b5297ca05739e69'
pins={
'TestOrcFile.testStripeLevelStats.orc':'7073bfad071d0eafa0420280cf14183352c5f327',
'TestStringDictionary.testRowIndex.orc':'cba483d1f070fcfb3a60f23f91ecc677236fb948',
'TestOrcFile.testWithoutIndex.orc':'a150df7ac5338777e497922783f08e32866d26fb',
'TestOrcFile.test1.orc':'4fb0beff868971efb653739fe6ae47a37e4a1c66',
'TestOrcFile.testSnappy.orc':'aa6cc9c9ba1a7284bee1d70f186d212d8659b3ef',
'TestOrcFile.testUnionAndTimestamp.orc':'377862dffe72653f7ee998c6ed0394062936886e',
'TestOrcFile.testDate1900.orc':'f51ffdbd03a43fadbedce302ffa8e5967a30ad59',
'orc-file-11-format.orc':'41653c840354a2711a262766ad0f170b34d2062c'}
rows=[]
for f,h in sorted(pins.items()):
 url=f'https://raw.githubusercontent.com/apache/orc/{commit}/examples/{f}'
 b=urllib.request.urlopen(url,timeout=60).read()
 g=hashlib.sha1(f'blob {len(b)}\0'.encode()+b).hexdigest();assert g==h
 (root/f).write_bytes(b);rows.append({'file':f,'url':url,'gitBlob':g,'sha256':hashlib.sha256(b).hexdigest(),'bytes':len(b)})
print(json.dumps({'commit':commit,'files':rows},sort_keys=True,separators=(',',':')))
