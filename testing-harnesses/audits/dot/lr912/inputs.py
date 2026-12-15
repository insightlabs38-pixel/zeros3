"""A constructed SQLite holdout using real bytes from a pinned CMake source tar."""
from pathlib import Path
import gzip,hashlib,json,shutil,sqlite3,tarfile
here=Path(__file__).resolve().parent
root=here.parent
assets=here/"inputs"
assets.mkdir(exist_ok=True)
raw=here/"raw"
raw.mkdir(exist_ok=True)
src=root/"ma3349/inputs/cmake-4.3.6.tar.gz"
expected="5f5ec0f2ca66b77bbf283279d2970b8dcf80d0423add634a9046f193aaf286ef"
def sha(f):
    with f.open("rb") as r:
        return hashlib.file_digest(r,"sha256").hexdigest()
assert sha(src)==expected
receipt_path=raw/"input.json"
if receipt_path.is_file():
    prior=json.loads(receipt_path.read_text())
    names={row["name"] for row in prior["files"]}
    required={"ext4.gz","ext4.raw","squashfs.gz","squashfs.raw","sqlite-dense.raw","sqlite-sparse.raw","sqlite-sparse.gz"}
    if prior.get("CMake_tar_sha256")==expected and prior.get("sqlite")==sqlite3.sqlite_version and names==required and all(
        (p:=assets/row["name"]).is_file() and p.stat().st_size==row["bytes"] and sha(p)==row["sha256"]
        for row in prior["files"]
    ):
        raise SystemExit(0)
for name in ("ext4","squashfs"):
    for mode in ("gz","raw"):
        dest=assets/f"{name}.{mode}"
        if not dest.exists():
            dest.symlink_to(root/"lr904/tmp"/dest.name)

dense=assets/"sqlite-dense.raw"
sparse=assets/"sqlite-sparse.raw"
dense2=dense.with_suffix(".tmp")
sparse2=sparse.with_suffix(".tmp")
for x in (dense2,sparse2):
    x.unlink(missing_ok=True)
with tarfile.open(src,"r:gz") as ar,sqlite3.connect(dense2) as db:
    avail=sorted((x for x in ar.getmembers() if x.isfile() and 512<=x.size<=65536),key=lambda x:(hashlib.sha256(x.name.encode()).digest(),x.name))
    chosen=sorted(avail[:1600],key=lambda x:x.name)
    assert len(chosen)==1600
    db.execute("PRAGMA page_size=4096")
    db.execute("PRAGMA journal_mode=OFF")
    db.execute("PRAGMA synchronous=OFF")
    db.execute("PRAGMA auto_vacuum=NONE")
    db.execute("CREATE TABLE files(path TEXT PRIMARY KEY, bytes BLOB NOT NULL) WITHOUT ROWID")
    db.executemany("INSERT INTO files VALUES(?,?)",[(x.name,ar.extractfile(x).read()) for x in chosen])
    db.commit()
    assert db.execute("PRAGMA integrity_check").fetchone()==("ok",)
    dense_pages=db.execute("PRAGMA page_count").fetchone()[0]
    assert not db.execute("PRAGMA freelist_count").fetchone()[0]
dense2.replace(dense)
shutil.copyfile(dense,sparse2)
with sqlite3.connect(sparse2) as db:
    db.execute("PRAGMA journal_mode=OFF")
    db.execute("PRAGMA synchronous=OFF")
    db.execute("PRAGMA secure_delete=ON")
    db.execute("DELETE FROM files WHERE path < ?",(chosen[1200].name,))
    db.commit()
    assert db.execute("PRAGMA integrity_check").fetchone()==("ok",)
    assert db.execute("SELECT count(*) FROM files").fetchone()[0]==400
    freelist=db.execute("PRAGMA freelist_count").fetchone()[0]
    assert db.execute("PRAGMA page_count").fetchone()[0]==dense_pages and freelist>dense_pages//3
sparse2.replace(sparse)
out=assets/"sqlite-sparse.gz"
with sparse.open("rb") as body,out.open("wb") as f,gzip.GzipFile(filename="",mode="wb",fileobj=f,mtime=0) as z:
    shutil.copyfileobj(body,z)
files=[{"name":f.name,"bytes":f.stat().st_size,"sha256":sha(f)} for f in sorted(assets.iterdir()) if f.suffix in {".raw",".gz"}]
assert len(files)==7
(raw/"input.json").write_text(json.dumps({"CMake_tar_sha256":expected,"sqlite":sqlite3.sqlite_version,
 "rows_dense":len(chosen),"rows_sparse":400,"page_count":dense_pages,"sparse_freelist":freelist,"files":files},indent=2)+"\n")
