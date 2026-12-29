import pathlib,sys,subprocess,tempfile,shutil,difflib
root=pathlib.Path('/tmp/zs-resume');p=pathlib.Path(__file__).parent;target=pathlib.Path(sys.argv[1]);assert subprocess.check_output(['git','hash-object',str(target)],text=True).strip()==(root/'studies/3422/out/final-engine.txt').read_text().strip();old=target.read_text()
with tempfile.TemporaryDirectory(prefix='zs-inline-project-')as temp:
 d=pathlib.Path(temp)
 for name in ['materialize.py','projection.go.txt']:shutil.copyfile(root/'studies/3409'/name,d/name)
 subprocess.check_call([sys.executable,str(d/'materialize.py'),str(target)])
 subprocess.check_call(['patch','--fuzz=0','-p1',str(target),str(d/'native.patch')],cwd=target.parent)
s=target.read_text();p.joinpath('dependency.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
p.joinpath('dependency-engine.txt').write_text(subprocess.check_output(['git','hash-object',str(target)],text=True))
