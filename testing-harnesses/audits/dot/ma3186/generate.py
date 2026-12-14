from pathlib import Path
import sys
uuid,out=map(Path,sys.argv[1:])
s=uuid.read_text()
def sub(a,b):
    global s
    if s.count(a)!=1:raise SystemExit("source marker changed: "+a[:85])
    s=s.replace(a,b)
sub('keys       []string   // ascending','''keys       []string // ascending, used when anchor encoding does not pay
    keyData string
    keyOffsets []uint32''')
sub('keys: make([]string, len(d.Entries)),\n','\n')
sub('''	ix.cost = int64(len(d.Entries)) * (16 + 16 + 32)
	for i, e := range d.Entries {''','''    ix.cost = int64(len(d.Entries)) * (16 + 32)
    if !ix.packSessionKeys(d.Entries) {
        ix.keys=make([]string,len(d.Entries))
        ix.cost+=16*int64(len(d.Entries))
    }
    for i, e := range d.Entries {''')
sub('''		ix.keys[i], ix.mans[i], ix.sums[i] = e.Key, uuid, sum
		ix.cost += int64(len(e.Key))''','''        if ix.keyOffsets==nil{
            ix.keys[i]=e.Key
            ix.cost+=int64(len(e.Key))
        }
        ix.mans[i],ix.sums[i]=uuid,sum''')
a=s.index('func (ix *snapshotIndex) find(')
b=s.index('\n// open validates snapshot',a)
s=s[:a]+'''// Keep short and weakly compressible key lists on the ordinary lookup.
const snapshotSessionKeyBlock=8
func snapshotSessionKeyPrefix(entries []snapshotEntryV1,i int)int{
    base:=i-i%snapshotSessionKeyBlock
    if i==base{return 0}
    k,anchor:=entries[i].Key,entries[base].Key
    var p int
    for p<255&&p<len(anchor)&&p<len(k)&&anchor[p]==k[p]{p++}
    return p
}
func (ix *snapshotIndex) packSessionKeys(entries []snapshotEntryV1)bool{
    n:=len(entries)
    if n<4096{return false}
    var packed,flat int64
    for i,e:=range entries{
        flat+=int64(len(e.Key))
        packed+=int64(1+len(e.Key)-snapshotSessionKeyPrefix(entries,i))
    }
    offsets:=4*int64(n+1)
    if packed>math.MaxUint32 || 4*(packed+offsets)>3*(flat+offsets){return false}
    ix.keyOffsets=make([]uint32,n+1)
    var b strings.Builder
    b.Grow(int(packed))
    for i,e:=range entries{
        ix.keyOffsets[i]=uint32(b.Len())
        prefix:=snapshotSessionKeyPrefix(entries,i)
        b.WriteByte(byte(prefix))
        b.WriteString(e.Key[prefix:])
    }
    ix.keyOffsets[n]=uint32(b.Len())
    ix.keyData=b.String()
    ix.cost+=int64(b.Len())+offsets
    return true
}
func (ix *snapshotIndex) keyCount()int{
    if ix.keyOffsets!=nil{return len(ix.keyOffsets)-1}
    return len(ix.keys)
}
func (ix *snapshotIndex) keyCompare(i int,key string)int{
    seg:=ix.keyData[ix.keyOffsets[i]:ix.keyOffsets[i+1]]
    p:=int(seg[0]);m:=min(p,len(key))
    anchor:=ix.keyOffsets[i-i%snapshotSessionKeyBlock]+1
    if c:=strings.Compare(ix.keyData[anchor:anchor+uint32(m)],key[:m]);c!=0{return c}
    if m<p{return 1}
    return strings.Compare(seg[1:],key[m:])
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
out.write_text(s)
