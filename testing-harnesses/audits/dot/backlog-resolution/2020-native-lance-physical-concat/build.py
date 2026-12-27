from pathlib import Path
import difflib,subprocess
d=Path(__file__).parent;s=Path('/tmp/zs-resume/studies/1991/final/zeros3.go').read_text();a='func runDataset(args []string) {'
o=s.replace(a,(d/'implementation.txt').read_text()+'\n'+a+'\nif len(args)>0&&args[0]=="lance-concat"{runDatasetLanceConcat(args[1:]);return}',1)
a='       zeros3 dataset lance-columns -store DIR [-generation N] (-columns A,B|-field-ids X,Y) [-output FILE] SOURCE FILE DEST|new'
o=o.replace(a,a+'\n       zeros3 dataset lance-concat -store DIR -sources PLAN.json [-output FILE] DEST|new',1)
o=subprocess.run(['gofmt'],input=o,text=True,capture_output=True,check=True).stdout
(d/'native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),o.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
