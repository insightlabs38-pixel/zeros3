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
    if dst.is_symlink() or any(q.is_symlink() for q in dst.parents):
        raise Exception('symlink: '+name)
    if dst.is_file():
        old=dst.read_bytes()
        prior=h(old)
        if prior==x['sha']:return
        if opts.check_only:raise Exception('unexpected local blob '+name)
        backup=Path('recovery-df9798/old')/(name+'.'+prior)
        if backup.is_symlink() or any(q.is_symlink() for q in backup.parents):
            raise Exception('symlink backup '+name)
        backup.parent.mkdir(parents=True,exist_ok=True)
        if not backup.exists():backup.write_bytes(old)
    elif opts.check_only:
        raise Exception('missing local file '+name)
    dst.parent.mkdir(parents=True,exist_ok=True)
    data=subprocess.check_output(['curl','-fsSL','--retry','2','--connect-timeout','10','--max-time','40',f'{base}/{x["ref"]}/{x["from"]}'])
    if h(data)!=x['sha']:raise Exception('git blob mismatch '+name)
    with tempfile.NamedTemporaryFile(dir=dst.parent,delete=False) as f:
        f.write(data)
        temp=Path(f.name)
    temp.replace(dst)
args=argparse.ArgumentParser(description='Restore exact DF97/98 support files without publishing.')
args.add_argument('--spec',type=Path,default=Path('recovery-pack-audit/df9798-minimum.json'))
args.add_argument('--workers',type=int,default=12)
args.add_argument('--overlay',type=Path,help='queue-inputs.json fetched and hash-verified at --overlay-ref')
args.add_argument('--overlay-ref',help='exact already-verified audit/dot commit containing the overlay')
args.add_argument('--check-only',action='store_true',help='verify local files without downloads or writes')
args.add_argument('--runtime-only',action='store_true',help='skip overlay-only reports and redacted archives; retain source, phase outputs and gates')
args.add_argument('--latest-owner',action='store_true',help='restore the DF99/100 native frontier and contiguous future audit inputs only')
profiles=args.add_mutually_exclusive_group()
profiles.add_argument('--df103-only',action='store_true',help='restore only the new owner queue and required cross-owner helpers')
profiles.add_argument('--df104105-only',action='store_true',help='restore only the pinned DF104/105 runtime queue and shared verifier tools')
profiles.add_argument('--df99100-only',action='store_true',help='restore the older queue and its dependencies without current-owner stages')
args.add_argument('--plan-only',action='store_true',help='count the exact selected manifest entries only, without fetching or writing')
args.add_argument('--shard',help='recover only one deterministic I/N subset of the exact pinned profile (2<=N<=16)')
opts=args.parse_args()
if opts.df103_only or opts.df99100_only or opts.df104105_only:
    opts.latest_owner=True
if opts.latest_owner:
    opts.runtime_only=True
    if not opts.overlay:args.error('--latest-owner requires a pinned overlay')
items=json.loads(opts.spec.read_text())
if bool(opts.overlay)!=bool(opts.overlay_ref):
    args.error('--overlay and --overlay-ref must be used together')
if opts.overlay:
    if not re.fullmatch(r'[0-9a-f]{40}',opts.overlay_ref):
        args.error('overlay ref must be an immutable commit')
    basepaths={x['to']:x for x in items}
    scope={x['to'].split('/')[0] for x in items if re.fullmatch(r'(?:ma|lr)\d+',x['to'].split('/')[0])}
    scope.update(('lr892','lr893','lr894','lr895','lr896','lr897','lr898','lr899','lr900','lr901','lr902','ma3282','ma3283','ma3284','ma3285','ma3286','ma3287','ma3288','ma3289','ma3290','ma3291','ma3292','ma3293','ma3294','ma3295','ma3296','ma3297','ma3298','ma3299','ma3300','ma3301','ma3302','ma3303','ma3305','ma3306','ma3307','ma3308','ma3309','ma3310','ma3311','ma3312','ma3314','ma3315','ma3316'))
    scope.difference_update(("ma3062","ma3263"))  # only their explicit bootstrap files are required
    selected_tools={'run-tools/resume-df9798-current.sh','run-tools/hydrate-df9798.sh','run-tools/register-current-publication.py','run-tools/restore-detached-test-inputs.py','run-tools/run-stamp-guard.sh','run-tools/qualify-df99100.sh'}
    latest_dependencies={
        'ma3299/generate.py','ma3301/generate.py','ma3301/ma3301_test.go','ma3301/run.exit',
        'ma3305/run.exit','lr898/fixture.py','lr900/extract.py','lr900/skip.go',
        'lr900/cdc_test.go','lr901/adaptive.go','lr901/run.exit','ma2510/tmp/srcmap.py'
    }
    selected_tools.update(('run-tools/resume-df99100-current.sh','run-tools/resume-df103-current.sh','run-tools/qualify-df103.sh','run-tools/run_phase.sh','run-tools/ready-phase-receipts.py','run-tools/bootstrap-df103-go.sh'))
    def current_owner_stage(path):
        stage=path.split('/')[0]
        if not re.fullmatch(r'(ma|lr)[0-9]+',stage):
            return False
        return int(stage[2:]) >= (3306 if stage.startswith('ma') else 902)
    for path,row in json.loads(opts.overlay.read_text())['inputs'].items():
        if opts.latest_owner and path not in selected_tools and path not in basepaths and path not in latest_dependencies and not current_owner_stage(path):
            continue
        if path not in selected_tools and path not in basepaths and path.split('/')[0] not in scope and not (opts.latest_owner and (path in latest_dependencies or current_owner_stage(path))):
            continue
        if '/upstream/' in path or '/src/' in path:
            continue
        if opts.runtime_only and path not in basepaths:
            if Path(path).name in {"PLAN.md","README.md"} or "/receipts/" in path:
                # GitHub retains these; no native stage reads them. Do not
                # omit raw phase files or completion markers.
                continue
        if not isinstance(row,dict) or row.get('source')!=path:
            continue  # original queue has derived data aliases; don't follow them
        basepaths[path]={'ref':opts.overlay_ref,'from':'testing-harnesses/audits/dot/'+path,'to':path,'sha':row['blob']}
    items=list(basepaths.values())

if opts.df103_only:
    required={
        'run-tools/run_phase.sh','run-tools/run-stamp-guard.sh',
        'run-tools/cache-reclaim.py','run-tools/qualify-df103.sh',
        'run-tools/resume-df103-current.sh','run-tools/bootstrap-df103-go.sh','ma2510/tmp/srcmap.py',
        'ma3335/owner-root.json','ma3335/hydrate.py','ma3335/run.sh',
    }
    linked={'ma3321/generate.py','ma3322/generate.py','ma3328/generate.py','ma3328/run.exit','ma3329/run.exit','ma3331/generate.py','ma3331/run.exit','ma3320/generate.py','lr900/skip.go','lr904/inputs.json','lr904/fill.py','lr904/verify.py','lr904/raw/input-receipt.jsonl','lr907/cold_test.go','lr908/generate.py','lr908/run.exit','run-tools/register-current-publication.py','run-tools/ready-phase-receipts.py'}
    def new_stage(path):
        stage=path.split('/')[0]
        m=re.fullmatch(r'(ma|lr)([0-9]+)',stage)
        if m is None:
            return False
        n=int(m[2])
        return 3335<=n<3382 if m[1]=='ma' else 910<=n<917
    items=[x for x in items if x['to'] in required or x['to'] in linked or new_stage(x['to'])]
    missing=required-{x['to'] for x in items}
    if missing:raise SystemExit('DF103 checkpoint missing bootstrap entries: '+', '.join(sorted(missing)))

if opts.df104105_only:
    required={
        'run-tools/run_phase.sh','run-tools/run-stamp-guard.sh',
        'run-tools/cache-reclaim.py','run-tools/qualify-df103.sh',
        'run-tools/resume-df103-current.sh','run-tools/bootstrap-df103-go.sh',
        'run-tools/ready-phase-receipts.py','run-tools/register-current-publication.py',
        'ma2510/tmp/srcmap.py',
        'ma3382/owner-root.json','ma3382/hydrate.py','ma3382/run.sh',
    }
    def integrated_stage(path):
        m=re.fullmatch(r'(ma|lr)([0-9]+)',path.split('/')[0])
        return m is not None and int(m[2]) >= (3382 if m[1]=='ma' else 917)
    items=[x for x in items if x['to'] in required or integrated_stage(x['to'])]
    missing=required-{x['to'] for x in items}
    if missing:raise SystemExit('DF104/105 checkpoint missing bootstrap entries: '+', '.join(sorted(missing)))

if opts.df99100_only:
    def newer_stage(path):
        p=path.split('/')[0]
        m=re.fullmatch(r'(ma|lr)([0-9]+)',p)
        return m is not None and int(m[2])>=(3335 if m[1]=='ma' else 909)
    items=[x for x in items if not newer_stage(x['to'])]
    required={'run-tools/resume-df99100-current.sh','ma3306/owner-root.json','ma3306/hydrate.py','lr908/run.sh'}
    missing=required-{x['to'] for x in items}
    if missing:raise SystemExit('DF99/100 checkpoint missing bootstrap entries: '+', '.join(sorted(missing)))

assert len({x['to'] for x in items})==len(items)
full_count=len(items)
shard_suffix=''
if opts.shard:
    m=re.fullmatch(r'([1-9][0-9]?)/([1-9][0-9]?)',opts.shard)
    if not m or not opts.overlay_ref:
        args.error('--shard needs a pinned overlay and a literal I/N')
    part,total=map(int,m.groups())
    if not 2<=total<=16 or not 1<=part<=total:
        args.error('--shard indices are one-based, with 2 to 16 total')
    items=sorted(items,key=lambda x:x['to'])[part-1::total]
    shard_suffix=f' shard {part}/{total} of {full_count} selected files'
if opts.plan_only:
    print(f'recovery profile{shard_suffix}: {len(items)} files; size cap 1024; ready={str(0<len(items)<=1024).lower()}')
    raise SystemExit(0 if 0<len(items)<=1024 else 2)
if not items or len(items)>1024 or not 1<=opts.workers<=24:
    raise SystemExit('Unexpected manifest length/worker count; use an exact owner profile or explicit --shard I/N with an immutable overlay')

fails=[]
with ThreadPoolExecutor(max_workers=opts.workers) as ex:
    futures={ex.submit(restore,x):x for x in items}
    for i,f in enumerate(as_completed(futures),1):
        try:f.result()
        except Exception as e:fails.append((futures[f]['to'],str(e)))
        if i%50==0: print(f'verified {i-len(fails)}/{i} files',flush=True)
for fail in fails: print(fail,file=sys.stderr)
if fails:sys.exit(1)
print(f'exact Git-blob recovery{shard_suffix}: {len(items)} files')
