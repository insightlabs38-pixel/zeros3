import pathlib,tempfile,subprocess,json,hashlib,sys
script=pathlib.Path(sys.argv[1]).resolve()
def git(repo,*args):return subprocess.check_output(['git','-C',str(repo),*args]).decode().strip()
def run(*args):return subprocess.run([sys.executable,str(script),*map(str,args)],capture_output=True,text=True)
with tempfile.TemporaryDirectory(prefix="manifest-fixture-") as tmp:
    tmp=pathlib.Path(tmp);repo=tmp/'repo';repo.mkdir();git(repo,"init","-q");git(repo,"config","user.name","Fixture");git(repo,"config","user.email","fixture@example.invalid")
    p=repo/"testing-harnesses/audits/dot/backlog-resolution";p.mkdir(parents=True)
    (p/"a.txt").write_bytes(b"literal\n")
    (p/"b.bin").write_bytes(bytes(range(256))*17)
    (repo/"zeros3.go").write_bytes(b"package main\n")
    git(repo,"add",".");git(repo,"commit","-qm","fixture")
    commit=git(repo,"rev-parse","HEAD")
    prefix="testing-harnesses/audits/dot/backlog-resolution/"
    def sha(q):return git(repo,"hash-object",str(q))
    rows=[dict(local="a.txt",remote=prefix+"a.txt",sha=sha(p/"a.txt")),dict(local="nested/b.bin",remote=prefix+"b.bin",sha=sha(p/"b.bin")),dict(local="alias.bin",remote=prefix+"b.bin",sha=sha(p/"b.bin"))]
    manifest=tmp/"manifest.json";manifest.write_text(json.dumps(dict(owner=commit,blob=sha(repo/"zeros3.go"),checkpoint="fixture",rows=rows)))
    ms=sha(manifest);out=tmp/"output";out.mkdir();(out/"a.txt").write_bytes(b"literal\n");(out/"alias.bin").write_bytes(b"wrong")
    q=run('--manifest',manifest,'--manifest-blob',ms,'--repo',repo,'--commit',commit,'--out',out,'--owner-out',out/'owner.go')
    assert q.returncode==0,q.stderr;result=json.loads(q.stdout)
    assert result['already_exact']==1 and result['restored']==2
    assert (out/'nested/b.bin').read_bytes()==(p/'b.bin').read_bytes()==(out/'alias.bin').read_bytes()
    assert (out/'owner.go').read_bytes()==(repo/'zeros3.go').read_bytes()
    q2=run('--manifest',manifest,'--manifest-blob',ms,'--out',out,'--check-only')
    assert q2.returncode==0 and json.loads(q2.stdout)['matches']==3
    q3=run('--manifest',manifest,'--manifest-blob','0'*40,'--out',out,'--check-only')
    assert q3.returncode!=0
    # A symlink within the destination must not be followed. The target is a
    # separately created benign fixture, not a system or user file.
    target=tmp/'untouched';target.write_bytes(b"untouched")
    (out/'alias.bin').unlink();(out/'alias.bin').symlink_to(target)
    q4=run('--manifest',manifest,'--repo',repo,'--commit',commit,'--out',out)
    assert q4.returncode!=0 and target.read_bytes()==b"untouched"
    print(json.dumps(dict(restored=result['restored'],already_exact=result['already_exact'],check_only=3,binary_aliases=2,owner_exact=True,wrong_manifest_refused=True,symlink_refused=True)))
