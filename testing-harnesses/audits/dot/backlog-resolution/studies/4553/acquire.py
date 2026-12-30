"""Original public filesystem test data from explicit pinned dfVFS revision."""
import pathlib,sys,hashlib,json,urllib.request
root=pathlib.Path(sys.argv[1]);root.mkdir(exist_ok=True);rev='3e38f3709e2389831ad9b3d75e81837c71460779'
items=[('ntfs.raw','29594d173b85c52560f4e0ced289fdb48bb4a136'),('ntfs-short_names.raw','d1506861ad7ec50d314b270a513eb4e93bbc583d'),('ntfs_object_id.raw','d76e42dadf408d33e553dfa9a11b3d9bdbcf70df'),('apfs.raw','5587de8ba4aec9f2682b4997c08f2edc4961970b')]
rows=[]
for name,blob in items:
 p=root/name
 if not p.exists():p.write_bytes(urllib.request.urlopen(f'https://raw.githubusercontent.com/log2timeline/dfvfs/{rev}/test_data/{name}',timeout=30).read())
 b=p.read_bytes();assert hashlib.sha1(b'blob '+str(len(b)).encode()+b'\0'+b).hexdigest()==blob;rows.append(dict(file=name,blob=blob,bytes=len(b),sha=hashlib.sha256(b).hexdigest(),revision=rev))
print(json.dumps(rows,separators=(',',':')))
