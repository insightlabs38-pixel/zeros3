import pathlib,subprocess,difflib,tempfile,os
p=pathlib.Path(__file__).parent;base=pathlib.Path('/tmp/zs-base235/zeros3.go');raw=base.read_bytes();orig=p/'native-before-format.patch'; orig.write_bytes((p/'native.patch').read_bytes()) if not orig.exists() else None
with tempfile.TemporaryDirectory(dir=os.environ.get('TMPDIR','/tmp')) as d:
 tmp=pathlib.Path(d)/'zeros3.go';tmp.write_bytes(raw);subprocess.run(['patch','--fuzz=0',str(tmp),str(orig)],check=True);subprocess.run(['gofmt','-w',str(tmp)],check=True);delta=''.join(difflib.unified_diff(raw.decode().splitlines(True),tmp.read_text().splitlines(True),'a/zeros3.go','b/zeros3.go')); assert len(delta.splitlines())<250;(p/'native.patch').write_text(delta)
