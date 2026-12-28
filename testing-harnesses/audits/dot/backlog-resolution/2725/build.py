from pathlib import Path
import sys,subprocess,tempfile,difflib
base=Path(sys.argv[1]).read_text()
with tempfile.TemporaryDirectory(dir='/workspace/scratch/59970b1bf780') as d:
 p=Path(d)/'zeros3.go';p.write_text(base)
 subprocess.run(['patch','--fuzz=0','-p1','-i',str(Path('studies/2711/out/candidate.patch').resolve())],cwd=d,check=True)
 s=p.read_text()
a='\tif x := f.unknownFeature(); x != "" {\n\t\treturn rep, f, fmt.Errorf("manifest-format: unsupported existing feature %q", x)\n\t}\n'
assert s.count(a)==1
b=a+'''\t// A verified protection twin may be ahead of a valid primary after a
\t// publication cut, but it must name this store, as refreshFormatTwin
\t// requires. Never replace a verified twin owned by another store.
\tif raw := readFormatTwin(root); raw != nil {
\t\tvar twin storeFormat
\t\tif json.Unmarshal(raw, &twin) != nil || twin.StoreID != f.StoreID {
\t\t\treturn rep, f, errors.New("manifest-format: FORMAT.json and its copy name different stores")
\t\t}
\t}
'''
s=s.replace(a,b)
Path('studies/2725/native.patch').write_text(''.join(difflib.unified_diff(base.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
