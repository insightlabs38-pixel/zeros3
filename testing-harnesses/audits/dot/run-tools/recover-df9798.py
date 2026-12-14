from concurrent.futures import ThreadPoolExecutor,as_completed
from pathlib import Path
import argparse,hashlib,json,re,subprocess,sys,tempfile
base='https://raw.githubusercontent.com/insightlabs38-pixel/zeros3'
def h(b):return hashlib.sha1(b'blob '+str(len(b)).encode()+b'\0'+b).hexdigest()
def restore(x):
    name=x['to']
    if not re.fullmatch(r'[\w.-]+(?:/[\w.-]+)*',name,flags=re.ASCII) or '..' in name.split('/'):
        raise Exception(name)
    src=x['from']
    if not re.fullmatch(r'[\w.-]+(?:/[\w.-]+)*',src,flags=re.ASCII) or '..' in src.split('/'):
        raise Exception(src)
    if not re.fullmatch(r'[0-9a-f]{40}',x['ref']) or not re.fullmatch(r'[0-9a-f]{40}',x['sha']):
        raise Exception(name)
    dst=Path(name)
    err=None
    if dst.is_symlink():raise Exception('symlink: '+name)
    if dst.is_file():
        if h(dst.read_bytes())==x['sha']:return
        backup=Path('recovery-df9798/old')/name
        backup.parent.mkdir(parents=True,exist_ok=True)
        if not backup.exists():backup.write_bytes(dst.read_bytes())
    dst.parent.mkdir(parents=True,exist_ok=True)
    if any(p.is_symlink() for p in dst.parents):raise Exception('symlink directory: '+name)
    data=subprocess.check_output(['curl','-fsSL','--retry','2','--connect-timeout','10','--max-time','40',f'{base}/{x["ref"]}/{x["from"]}'])
    if h(data)!=x['sha']:raise Exception('git blob mismatch '+name)
    with tempfile.NamedTemporaryFile(dir=dst.parent,delete=False) as f:
        f.write(data)
        temp=Path(f.name)
    temp.replace(dst)
args=argparse.ArgumentParser(description='Restore exact DF97/98 support files without publishing.')
args.add_argument('--spec',type=Path,default=Path('recovery-pack-audit/df9798-minimum.json'))
args.add_argument('--workers',type=int,default=12)
opts=args.parse_args()
items=json.loads(opts.spec.read_text())
if not items or len(items)>850 or not 1<=opts.workers<=24:
    raise SystemExit('Unexpected manifest length or worker count')
assert len({x['to'] for x in items})==len(items)
fails=[]
with ThreadPoolExecutor(max_workers=opts.workers) as ex:
    futures={ex.submit(restore,x):x for x in items}
    for i,f in enumerate(as_completed(futures),1):
        try:f.result()
        except Exception as e:fails.append((futures[f]['to'],str(e)))
        if i%50==0: print(f'verified {i-len(fails)}/{i} files',flush=True)
for fail in fails: print(fail,file=sys.stderr)
if fails:sys.exit(1)
print(f'exact Git-blob recovery: {len(items)} files')
