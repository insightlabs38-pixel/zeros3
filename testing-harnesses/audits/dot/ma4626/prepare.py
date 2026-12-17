from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
old='e:=checkBackupImage(dest,func(l backupInventoryLine){count++;logical+=l.size})'
new='e:=checkBackupImage(dest,fmt.Sprintf("%x",sha256.Sum256(inv.Bytes())),int64(inv.Len()),func(l backupInventoryLine){count++;logical+=l.size})'
assert s.count(old)==1
b.write_text(s.replace(old,new).replace('TestMA4598VerifyCopyScratch','TestMA4626VerifyCopyScratch'))
