import sys
from pathlib import Path
import subprocess
owner,out,fuzz=map(Path,sys.argv[1:])
prior=Path(__file__).resolve().parent.parent/'ma3171/generate.py'
subprocess.run([sys.executable,str(prior),str(owner),str(out),str(fuzz)],check=True)
file=out/'zeros3.go'
s=file.read_text()
def sub(a,b):
    global s
    if s.count(a)!=1:raise SystemExit(f"source marker changed {a[:90]}")
    s=s.replace(a,b)
sub('var ma3171Compact atomic.Bool','''var ma3171Compact atomic.Bool
var ma3184Mode atomic.Int32''')
sub('\tkeys       []string   // ascending','''    keys []string // ascending
    keyData string
    keyOffsets []uint32
    keyBlock int''')
sub('keys: make([]string, len(d.Entries)),', '')
a='''    if ma3171Compact.Load(){'''
b='''    mode:=ma3184Mode.Load()
    if mode>0{
        if mode==2{ix.keyBlock=8}
        ix.keyOffsets=make([]uint32,len(d.Entries)+1)
        var total int
        for i,e:=range d.Entries{
            p:=ix.prefix(i,d.Entries)
            total+=len(e.Key)-p
            if mode==2{total++}
        }
        if uint64(total)>math.MaxUint32 {return nil,errSnapshotSessionsBusy}
        var b strings.Builder
        b.Grow(total)
        for i,e:=range d.Entries{
            ix.keyOffsets[i]=uint32(b.Len())
            p:=ix.prefix(i,d.Entries)
            if mode==2{b.WriteByte(byte(p))}
            b.WriteString(e.Key[p:])
        }
        ix.keyOffsets[len(d.Entries)]=uint32(b.Len())
        ix.keyData=b.String()
        ix.cost+=int64(b.Len()+4*len(ix.keyOffsets)-16*len(d.Entries))
    }else{
        ix.keys=make([]string,len(d.Entries))
    }
    if ma3171Compact.Load(){'''
sub(a,b)
sub('ix.keys[i],ix.sums[i]=e.Key,sum','''if ix.keyOffsets==nil{
            ix.keys[i]=e.Key
            ix.cost+=int64(len(e.Key))
        }
        ix.sums[i]=sum''')
sub('\n\t\tix.cost += int64(len(e.Key))','')
a=s.index('func (ix *snapshotIndex) find(');b=s.index('\n// open validates snapshot',a)
s=s[:a]+'''func (ix *snapshotIndex) prefix(i int,rows []snapshotEntryV1) int{
    if ix.keyBlock==0||i%ix.keyBlock==0{return 0}
    g,k:=rows[i-i%ix.keyBlock].Key,rows[i].Key
    var p int
    for p<255&&p<len(g)&&p<len(k)&&g[p]==k[p]{p++}
    return p
}
func (ix *snapshotIndex) keyCount() int{
    if ix.keyOffsets!=nil{return len(ix.keyOffsets)-1}
    return len(ix.keys)
}
func (ix *snapshotIndex) keyCompare(i int,key string)int{
    seg:=ix.keyData[ix.keyOffsets[i]:ix.keyOffsets[i+1]]
    if ix.keyBlock==0{return strings.Compare(seg,key)}
    prefix:=int(seg[0])
    end:=min(prefix,len(key))
    base:=ix.keyOffsets[i-i%ix.keyBlock]+1
    if c:=strings.Compare(ix.keyData[base:base+uint32(end)],key[:end]);c!=0{return c}
    if end<prefix{return 1}
    return strings.Compare(seg[1:],key[end:])
}
func (ix *snapshotIndex) find(key string) (int, bool) {
    if ix.keyOffsets==nil{
        i:=sort.SearchStrings(ix.keys,key)
        return i,i<len(ix.keys)&&ix.keys[i]==key
    }
    n:=ix.keyCount()
    i:=sort.Search(n,func(i int)bool{return ix.keyCompare(i,key)>=0})
    return i,i<n&&ix.keyCompare(i,key)==0
}
'''+s[b:]
sub('Session: token, Entries: len(ix.keys)','Session: token, Entries: ix.keyCount()')
file.write_text(s)
