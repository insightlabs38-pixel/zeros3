"""Original official ARM64/RISC-V XZ profiles plus actual cross-built chain cases."""
import hashlib,json,pathlib,subprocess,sys
base=pathlib.Path(sys.argv[1]);d=base/'zs-xz-stream3814';d.mkdir(exist_ok=True)
study=pathlib.Path(__file__).resolve().parents[1]
sha=lambda b:hashlib.sha256(b).hexdigest()
rows=[]
for x in json.load(open(study/'3627/out/producers.json')):
    p=pathlib.Path(x['path']);wire=p.read_bytes();raw=subprocess.check_output(['xz','-dc'],input=wire)
    assert sha(wire)==x['wire_sha'] and sha(raw)==x['raw_sha'] and len(raw)==x['size']
    rows.append(dict(name=x['name'],path=str(p),size=len(raw),wire_sha=sha(wire),raw_sha=sha(raw)))
pinned={r['name']:r for r in json.load(open(study/'3620/out/result.json'))}
for name,source,flags,check in [
 ('a-delta','arm64-text',['--arm64=start=4294963200','--delta=dist=4'],'sha256'),
 ('delta-a','arm64-text',['--delta=dist=17','--arm64=start=4096'],'crc64'),
 ('rv-delta','riscv64-text',['--riscv=start=4294967294','--delta=dist=3'],'crc32'),
 ('delta-rv','riscv64-text',['--delta=dist=9','--riscv=start=4098'],'sha256'),
 ('a-rv','arm64-4096',['--arm64=start=4096','--riscv=start=4098'],'crc64'),
 ('rv-a','riscv64-4096',['--riscv=start=4294967294','--arm64=start=4294963200'],'none'),
 ('a-delta-rv','arm64-4294963200',['--arm64=start=4096','--delta=dist=7','--riscv=start=4098'],'sha256'),
 ('rv-delta-arm','riscv64-4294963200',['--riscv=start=4098','--delta=dist=9','--arm=start=4096'],'crc32')]:
    x=pinned[source];original=pathlib.Path(x['raw']).read_bytes();assert sha(original)==x['raw_sha']
    raw=original[:min(len(original),262151)]
    wire=subprocess.check_output(['xz','-c','--threads=1','--block-size=8197','--check='+check,*flags,'--lzma2=dict=64KiB'],input=raw)
    assert subprocess.check_output(['xz','-dc'],input=wire)==raw
    p=d/(name+'.xz');p.write_bytes(wire)
    rows.append(dict(name=name,path=str(p),size=len(raw),wire_sha=sha(wire),raw_sha=sha(raw)))
print(json.dumps(rows,indent=2))
