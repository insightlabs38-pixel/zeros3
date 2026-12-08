from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text()
pairs=[
 ('r.disk.put(name, idx, p.data)','r.disk.putGroup333(name, idx, p.data)'),
 ('r.disk.get(name, idx, int(min(remotePageBytes, size-idx*remotePageBytes)))','r.disk.getGroup333(name, idx, int(min(remotePageBytes, size-idx*remotePageBytes)))'),
 ('r.disk.put(name, run[i].k.idx, run[i].data)','r.disk.putGroup333(name, run[i].k.idx, run[i].data)'),
 ('r.disk.drop(name, i, width)','r.disk.dropGroup333(name, i, width)'),
 ('rs.disk.forget(remoteDiskName(','rs.disk.forgetGroup333(remoteDiskName('),
]
for a,b in pairs:
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
a=s.index('func (c *remoteDiskCache) slot()')
s=s[:a]+'''// lr333Group is a research-only switch: no production or fixture migration.
var lr333Group int64

func cacheGroup333(name string, idx int64) (string,int64) {
    if lr333Group<=0 {return name,idx}
    return strings.TrimSuffix(name,".rpc")+".g"+strconv.FormatInt(lr333Group,36)+"."+strconv.FormatInt(idx/lr333Group,36)+".rpc",idx%lr333Group
}

func (c *remoteDiskCache) putGroup333(name string,idx int64,data []byte) {
    name,idx=cacheGroup333(name,idx)
    c.put(name,idx,data)
}

func (c *remoteDiskCache) getGroup333(name string,idx int64,n int)([]byte,bool) {
    name,idx=cacheGroup333(name,idx)
    return c.get(name,idx,n)
}

func (c *remoteDiskCache) dropGroup333(name string,idx,width int64) {
    name,idx=cacheGroup333(name,idx)
    c.drop(name,idx,width)
}

func (c *remoteDiskCache) forgetGroup333(name string) {
    if lr333Group<=0 {c.forget(name);return}
    prefix:=strings.TrimSuffix(name,".rpc")+".g"+strconv.FormatInt(lr333Group,36)+"."
    ents,_:=os.ReadDir(c.dir)
    for _,ent:=range ents {
        if n:=ent.Name();strings.HasPrefix(n,prefix)&&strings.HasSuffix(n,".rpc") {
            c.forget(n)
        }
    }
}

'''+s[a:]
Path(argv[2]).write_text(s)
