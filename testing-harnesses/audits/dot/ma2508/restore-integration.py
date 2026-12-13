from pathlib import Path
import hashlib,json,re,subprocess,sys
spec=json.loads(Path(sys.argv[1]).read_text())
prior=Path(sys.argv[2]);out=Path(sys.argv[3])
repo=spec['repository'];ref=spec['revision']
assert repo=="insightlabs38-pixel/zeros3" and re.fullmatch('[a-f0-9]{40}',ref)
def blob(data):
    return hashlib.sha1(f"blob {len(data)}\0".encode()+data).hexdigest()
entries={};reuse=0;fetch=[]
out.mkdir(parents=True,exist_ok=True)
for f in spec['files']:
    path,want=f['path'],f['git_blob']
    if path in entries or not re.fullmatch(r'(go\.(mod|sum)|zeros3[a-zA-Z0-9_]*\.go)',path) or not re.fullmatch(r'[0-9a-f]{40}',want):
        raise SystemExit("unexpected root metadata")
    entries[path]=want
    dst=out/path
    if dst.exists():
        if dst.is_symlink() or not dst.is_file() or blob(dst.read_bytes())!=want:
            raise SystemExit(f"mismatched existing root {path}")
        continue
    old=prior/path
    if old.is_file() and blob(old.read_bytes())==want:
        data=old.read_bytes();reuse+=1
    else:
        url=f"https://raw.githubusercontent.com/{repo}/{ref}/{path}"
        data=subprocess.run(["curl","-fsSL","--connect-timeout","15","--max-time","90","--retry","1",url],
            check=True,stdout=subprocess.PIPE).stdout
        fetch.append(path)
    if blob(data)!=want:
        raise SystemExit(f"mismatched immutable root {path}")
    with dst.open("xb") as got:got.write(data)
if entries.get("zeros3.go")!=spec['engine']:
    raise SystemExit("engine pin mismatch")
print(json.dumps({'immutable_commit':ref,'engine':spec['engine'],'root_files':len(entries),'reused_this_run':reuse,'retrieved_this_run':fetch}))
