import pathlib,sys,subprocess,difflib,re
d=pathlib.Path(sys.argv[2]);s=pathlib.Path(sys.argv[1]).read_text()
core=(d/'generated-core.txt').read_text();impl=(d/'implementation.txt').read_text()
# Human-facing messages retain domain terminology rather than internal prefix.
core=re.sub(r'"([^"\n]*)deltaNativeDV([^"\n]*)"',r'"\1deletion vector\2"',core)
anchor='func runDataset(args []string) {'
assert s.count(anchor)==1
o=s.replace(anchor,core+'\n'+impl+'\n'+anchor+'''
    if len(args)>0&&(args[0]=="delta-closure"||args[0]=="delta-tree"){runDatasetDelta(args[1:],args[0]=="delta-tree");return}
''',1)
a='       zeros3 dataset zarr [flags] CATALOG.json s3://BUCKET/PREFIX/'
assert o.count(a)==1
o=o.replace(a,a+'\n       zeros3 dataset delta-closure -store DIR [-generation N] [-version V] [-path PREFIX] [-deep] SOURCE\n       zeros3 dataset delta-tree -store DIR [-generation N] [-version V] [-path PREFIX] [-deep] SOURCE DEST|new',1)
o=subprocess.run(['gofmt'],input=o,text=True,capture_output=True,check=True).stdout
(d/'native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),o.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
