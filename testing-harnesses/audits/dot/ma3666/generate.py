from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3658/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
old='''	return s.findHistoryVersionLocked(bucket,key,version)'''
assert s.count(old)==1
s=s.replace(old,'''	if ma3666UseProjection { return s.findHistoryVersionLocked(bucket,key,version) }
	list,err:=s.histFind(bucket,key)
	if err!=nil{return nil,err}
	for _,row:=range list {if row.versionID==version{return row,nil}}
	return nil,errNoSuchVersion''')
s=s.replace('func (s *Store) findHistoryVersion(bucket','var ma3666UseProjection bool\n\nfunc (s *Store) findHistoryVersion(bucket',1)
b.write_text(s)
