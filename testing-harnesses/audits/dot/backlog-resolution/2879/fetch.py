import base64,hashlib,json,pathlib,urllib.request,sys
repo="samtools/samtools";blob="a0596cc2f8cc42a9f2bf547e46f9c58bad74b701";path="test/mpileup/ce#large_seq.bam"
with urllib.request.urlopen(f"https://api.github.com/repos/{repo}/git/blobs/{blob}",timeout=20) as f:
 data=json.loads(f.read(2<<20))
assert data["sha"]==blob and data["size"]==345315
b=base64.b64decode(data["content"]);assert len(b)==data["size"]
assert hashlib.sha1(b"blob "+str(len(b)).encode()+b"\0"+b).hexdigest()==blob
pathlib.Path(sys.argv[1]).write_bytes(b)
print(json.dumps(dict(repository=repo,source_path=path,blob=blob,bytes=len(b),sha256=hashlib.sha256(b).hexdigest()),indent=2))
