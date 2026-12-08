from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text()
s=s.replace('LR333','MA668')
s=s.replace('"strconv"\n','')
a=s.index('\tconcurrentReceipts660 = true')
b=s.index('\toldRam := remoteCacheBytes',a)
s=s[:a]+s[b:]
s=s.replace('[]int64{512 << 10, 4 << 20, 8 << 20}', '[]int64{4 << 20, 16 << 20}')
s=s.replace('patchnotused','')
s=s.replace('pattern=%s group=%d requests=', 'pattern=%s requests=')
s=s.replace('cap, pattern, group, 96*','cap, pattern, 96*')
# This is stock native logical accounting; measure physical bytes but do not
# enforce the experimental receipt's contract.
i=s.index('\n\t\t\t\tif post.DiskBytes != p')
j=s.index('\n\t\t\t})',i)
s=s[:i]+s[j:]
s=s.replace('cachePhysical656(t, rs.disk.dir)','cachePhysical668(t, rs.disk.dir)')
s+='''\nfunc cachePhysical668(t *testing.T,dir string)(int64,int) {
 d,e:=os.ReadDir(dir);mustOK(t,e);var n int64
 for _,p:=range d{n+=allocatedBytes(filepath.Join(dir,p.Name()))}
 return n,len(d)
}
'''
Path(argv[2]).write_text(s)
