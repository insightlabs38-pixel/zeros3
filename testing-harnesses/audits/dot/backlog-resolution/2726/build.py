from pathlib import Path
import subprocess,tempfile,sys,difflib
base=Path(sys.argv[1]).read_text()
with tempfile.TemporaryDirectory(dir='/workspace/scratch/59970b1bf780') as d:
 p=Path(d)/'zeros3.go';p.write_text(base)
 subprocess.run(['patch','--fuzz=0','-p1','-i',str(Path('studies/2712/native.patch').resolve())],cwd=d,check=True)
 s=p.read_text()
a='''\tactivateJournal := research.binary
\tactivateFormat := activateJournal || research.multipartPages || research.multipartAdopt || research.snapshotPages
'''
assert s.count(a)==1
b='''\tmultipart := research.multipartPages || research.multipartAdopt
\tallowJ1 := os.Getenv("ZEROS3_JOURNAL_FORMAT") == "j1"
\t// Re-enabling the existing experimental writer on an already fenced J1
\t// store does not require repeating the explicit environment selection.
\tif multipart && !allowJ1 {
\t\tif f, err := readStoreFormat(root); err == nil {
\t\t\tallowJ1 = slices.Contains(f.Features, multipartJ1Feature)
\t\t}
\t}
\tactivateJournal := research.binary || multipart && !allowJ1
\tactivateFormat := activateJournal || multipart || research.snapshotPages
'''
s=s.replace(a,b)
# Recheck under the acquired writer role: the preflight had no lock.
a='\tif activateJournal && s.journal.group == nil {'
assert s.count(a)==1
b='\tif s.journal.group == nil && (research.binary || multipart && os.Getenv("ZEROS3_JOURNAL_FORMAT") != "j1" && !slices.Contains(s.formatSnapshot().Features, multipartJ1Feature)) {'
s=s.replace(a,b)
Path('studies/2726/native.patch').write_text(''.join(difflib.unified_diff(base.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
