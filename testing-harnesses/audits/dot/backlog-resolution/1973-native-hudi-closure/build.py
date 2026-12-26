from pathlib import Path
import subprocess,difflib
d=Path(__file__).parent;s=Path('/tmp/zs-base215/zeros3.go').read_text()
a='func runDataset(args []string) {'
o=s.replace(a,(d/'generated-core.txt').read_text()+'\n'+(d/'implementation.txt').read_text()+'\n'+a+'\nif len(args)>0&&(args[0]=="hudi-closure"||args[0]=="hudi-tree"){runDatasetHudi(args[1:],args[0]=="hudi-tree");return}',1)
a='       zeros3 dataset zarr [flags] CATALOG.json s3://BUCKET/PREFIX/'
assert o.count(a)==1
o=o.replace(a,a+'\n       zeros3 dataset hudi-closure -store DIR [-generation N] [-path PREFIX] [-deep] SOURCE\n       zeros3 dataset hudi-tree -store DIR [-generation N] [-path PREFIX] [-deep] SOURCE DEST|new',1)
o=subprocess.run(['gofmt'],input=o,text=True,capture_output=True,check=True).stdout
(d/'native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),o.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
