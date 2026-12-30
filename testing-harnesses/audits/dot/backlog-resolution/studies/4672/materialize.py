import pathlib,sys,difflib,tempfile,subprocess
p=pathlib.Path(sys.argv[1]);old=p.read_text()
with tempfile.TemporaryDirectory() as d:
 q=pathlib.Path(d)/'zeros3.go';q.write_text(old);subprocess.run([sys.executable,str(pathlib.Path(__file__).with_name('transform.py')),str(q)],check=True);s=q.read_text()
pathlib.Path(__file__).with_name('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
