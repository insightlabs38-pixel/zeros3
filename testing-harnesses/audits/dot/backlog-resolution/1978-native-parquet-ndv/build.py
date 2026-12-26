from pathlib import Path
import difflib,subprocess
d=Path(__file__).parent;s=Path('/tmp/zs-base215/zeros3.go').read_text();anchor='func runDataset(args []string) {'
o=s.replace(anchor,(d/'generated-core.txt').read_text()+'\n'+(d/'implementation.txt').read_text()+'\n'+anchor+'\nif len(args)>0&&args[0]=="ndv"{runDatasetNDV(args[1:]);return}',1)
a='       zeros3 dataset zarr [flags] CATALOG.json s3://BUCKET/PREFIX/'
o=o.replace(a,a+'\n       zeros3 dataset ndv -store DIR [-generation N] (-field PATH|-field-id N) -type TYPE [-lg-k N] TREE FILE...',1)
a='\tfacts         factsLog'
assert o.count(a)==1
o=o.replace(a,a+'\n\tndvMu sync.Mutex',1)
o=subprocess.run(['gofmt'],input=o,text=True,capture_output=True,check=True).stdout;(d/'native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),o.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
