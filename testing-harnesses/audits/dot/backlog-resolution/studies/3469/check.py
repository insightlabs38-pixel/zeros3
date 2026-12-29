import pathlib,sys,subprocess,tempfile,json,hashlib
base=pathlib.Path(sys.argv[1]);d=base/'zs-erofs3448/sparse3467';t=base/'zs-erofs3448/root/usr/bin';tar=d/'normalized-a.tar';idx=d/'official-normalized.idx';idx.unlink(missing_ok=True)
a=subprocess.run([str(t/'mkfs.erofs'),'-b512','--tar=i','-T1610000000','-U12345678-1234-5678-9abc-def012345678','--all-root','--workers=1',str(idx),str(tar)],capture_output=True,check=True)
with tempfile.TemporaryDirectory(dir=d)as tmp:
 x=pathlib.Path(tmp)/'out';x.mkdir();q=subprocess.run([str(t/'fsck.erofs'),'--device='+str(tar),'--extract='+str(x),'--no-preserve-owner',str(idx)],capture_output=True,check=True)
 rows=[dict(path=str(p.relative_to(x)),size=p.stat().st_size,sha=hashlib.sha256(p.read_bytes()).hexdigest())for p in sorted(x.rglob('*'))if p.is_file()]
 assert not (x/'sparse.bin').is_file() and any(r['path']=='GNUSparseFile.0/sparse.bin' and r['size']==25088 for r in rows)
 print(json.dumps(dict(producer_exit=a.returncode,fsck_exit=q.returncode,index_size=idx.stat().st_size,index_sha=hashlib.sha256(idx.read_bytes()).hexdigest(),actual_extracted_rows=rows,expected_sparse_logical_size=64<<20,semantic_equal=False),indent=2))
