from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
q='''prior, err := readBoundedFile(path, metaPageLimit)
\tif err == nil {
\t\tif !bytes.Equal(prior, body) {'''
assert s.count(q)==1
s=s.replace(q,'''same,err:=equalStoredSnapshotPage(path,body,metaPageLimit)
    if err==nil{
        if !same{''')
src=Path(__file__).resolve().parent.parent.joinpath("ma3307/generate.py").read_text()
i=src.index("func ma3307CompareBounded(")
j=src.index("\n'''",i)
s+="\n"+src[i:j].replace("ma3307CompareBounded","equalStoredSnapshotPage")+"\n"
assert "ma3307" not in s
b.write_text(s)
