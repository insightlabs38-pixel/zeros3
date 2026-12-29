import pathlib,sys,os,hashlib,json,subprocess,tempfile
base=pathlib.Path(sys.argv[1]);d=base/'zs-erofs3448/sparse3472';d.mkdir(exist_ok=True);src=d/'source';src.mkdir(exist_ok=True);go=(base/'zs-dot.xdz0Ui/toolchain/go/bin/go').read_bytes();p=src/'sparse.bin'
with p.open('wb')as f:
 f.truncate(64<<20)
 for i,off in enumerate((0,16<<20,(64<<20)-8192)):
  f.seek(off);f.write(go[i*8192:(i+1)*8192])
(src/'plain.txt').write_bytes(b'actual sparse native tar interoperability\n')
for q in [src,*src.iterdir()]:os.utime(q,(1610000000,1610000000))
root=pathlib.Path(__file__).resolve().parent.parent
src_code=(root/'3468/producer.py').read_text().split("a=produce(d/'normalized-a.tar')")[0].replace('sparse3467','sparse3472');exec(compile(src_code,'normalized-producer','exec'))
tar_a=produce(d/'normalized-a.tar');tar_b=produce(d/'normalized-b.tar');assert tar_a==tar_b
idx_code=(root/'3470/index.py').read_text().split("a=produce(d/'custom-a.idx')")[0].replace('sparse3467','sparse3472');exec(compile(idx_code,'custom-index','exec'))
a=produce(d/'custom-a.idx');b=produce(d/'custom-b.idx');assert a==b
with tempfile.TemporaryDirectory(dir=d)as tmp:
 out=pathlib.Path(tmp)/'out';out.mkdir();q=subprocess.run([str(base/'zs-erofs3448/root/usr/bin/fsck.erofs'),'--device='+str(tar),'--extract='+str(out),'--no-preserve-owner',str(d/'custom-a.idx')],capture_output=True,check=True)
 for n in ['plain.txt','sparse.bin']:
  p=out/n;x=d/'source'/n;assert p.is_file()and p.stat().st_size==x.stat().st_size and sha(p.read_bytes())==sha(x.read_bytes())
 a.update(external_fsck_exit=q.returncode,logical_size=64<<20,logical_sha=sha((out/'sparse.bin').read_bytes()),external_full_extraction_equal=True,tar_reference=tar_a)
print(json.dumps(a,indent=2))
