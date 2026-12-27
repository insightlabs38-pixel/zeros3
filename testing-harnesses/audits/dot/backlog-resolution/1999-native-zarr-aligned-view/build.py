from pathlib import Path
import difflib,subprocess
d=Path(__file__).parent;s=Path('/tmp/zs-base215/zeros3.go').read_text();a='func runDataset(args []string) {'
o=s.replace(a,(d/'implementation.txt').read_text()+'\n'+a+'\nif len(args)>0&&args[0]=="zarr-view"{runDatasetZarrView(args[1:]);return}',1)
a='       zeros3 dataset zarr [flags] CATALOG.json s3://BUCKET/PREFIX/'
o=o.replace(a,a+'\n       zeros3 dataset zarr-view -store DIR [-generation N] [-array PATH] -start A,B -end C,D SOURCE DEST|new',1)
o=subprocess.run(['gofmt'],input=o,text=True,capture_output=True,check=True).stdout;(d/'native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),o.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
