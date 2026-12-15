from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3658/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
old='''    v,e:=ns.hist.g.findEncodedHistoryVersion(p,version)'''
assert s.count(old)==1
s=s.replace(old,'''    // The full reader is cheaper for tiny history chains.
    if count,n:=binary.Uvarint(p);n>0&&count<4 {
        rows,err:=ns.hist.g.decodeHistory(p)
        if err!=nil{return nil,ns.fail(err)}
        for _,row:=range rows{if row.versionID==version{return row,nil}}
        return nil,errNoSuchVersion
    }
'''+old,1)
b.write_text(s)
