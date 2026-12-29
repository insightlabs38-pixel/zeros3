import pathlib,sys,subprocess,tempfile,shutil,difflib,hashlib
root=pathlib.Path('/tmp/zs-resume');p=pathlib.Path(__file__).parent
target=pathlib.Path(sys.argv[1]);old=target.read_text()
def git(p):return subprocess.check_output(['git','hash-object',str(p)],text=True).strip()
assert git(target)==(root/'studies/3392/out/final-engine.txt').read_text().strip()
metadata=[]
# Only the three accepted sibling feature sources needed by this CLI:
# native xattrs, projection and existing FS CLI. Do not reapply producer guard
# receipts or reuse partial failed preflight.
for n,file in [(3405,'xattrs.go.txt'),(3409,'projection.go.txt'),(3393,'cli.go.txt')]:
 with tempfile.TemporaryDirectory(prefix='zs-interop3413-')as temp:
  d=pathlib.Path(temp)
  for name in ['materialize.py',file]:shutil.copyfile(root/'studies'/str(n)/name,d/name)
  subprocess.check_call([sys.executable,str(d/'materialize.py'),str(target)])
  patch=d/'native.patch'
  subprocess.check_call(['patch','--fuzz=0','-p1',str(target),str(patch)],cwd=target.parent)
  metadata.append((n,hashlib.sha256((d/file).read_bytes()).hexdigest(),git(target)))
s=target.read_text();p.joinpath('dependency.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
p.joinpath('dependency-engine.txt').write_text(git(target)+'\n')
p.joinpath('dependency-sources.txt').write_text(''.join(f'{n} {sha} {engine}\n'for n,sha,engine in metadata))
