from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a='''type qpKnown struct {
	mu      sync.Mutex
	groups  [2]map[qpFactKey]*qpGroup // nil: looked for on disk, and not there'''
b='''type qpKnown struct {
 mu sync.Mutex
 pageHeaders [2]map[relHeaderKey]*relHeaderDir
 pageBuilding int64 // transient complete-directory learners, separately bounded
 groups [2]map[qpFactKey]*qpGroup // nil: looked for on disk, and not there'''
assert s.count(a)==1;s=s.replace(a,b)
a='''		k.counted = [2]map[[32]byte]float64{nil, k.counted[0]}
		k.sketch, k.last, k.bytes = nil, nil, 0'''
b='''  k.counted=[2]map[[32]byte]float64{nil,k.counted[0]}
  k.pageHeaders=[2]map[relHeaderKey]*relHeaderDir{nil,k.pageHeaders[0]}
  k.sketch,k.last,k.bytes=nil,nil,0'''
assert s.count(a)==1;s=s.replace(a,b)
a='''type relColumn struct {
	r     io.ReaderAt'''
b='''type relColumn struct {
 headerCache *qpKnown
 headerKey relHeaderKey
 headerDir *relHeaderDir
 headerAt int
 headerLearn []repPQPage
 headerReserved bool
 headerCanLearn bool
 r io.ReaderAt'''
assert s.count(a)==1;s=s.replace(a,b)
a='''func (c *relColumn) header() error {
	var p *repPQPage'''
b='''func (c *relColumn) header() error {
 if d:=c.headerDir;d!=nil&&c.headerAt<len(d.pages){
  p:=&d.pages[c.headerAt]
  // Before the first data page, read/validate the ordinary dictionary and
  // any preceding index header. All later gaps were seen in the full walk.
  if !(c.headerAt==0&&c.from<p.Off){
   if c.from<=p.Off&&p.End()<=c.end&&p.NumValues>0&&int64(p.NumValues)<=c.rows-c.known&&p.RepLen==0{
    c.pages=append(c.pages,relPage{h:p,row:c.known,n:int64(p.NumValues)})
    c.known+=int64(p.NumValues);c.from=p.End();c.headerAt++
    return nil
   }
   c.headerDir=nil // never infer a page if geometry is inconsistent
  }
 }
 var p *repPQPage'''
assert s.count(a)==1;s=s.replace(a,b)
a='''			c.pages = append(c.pages, relPage{h: p, row: c.known, n: n})
			c.known += n
		}
	}
	return nil
}

var relStored'''
b='''   c.pages=append(c.pages,relPage{h:p,row:c.known,n:n})
   c.known+=n
   c.noteHeader(p)
  }
 }
 if c.headerCanLearn&&c.from==c.end&&c.known==c.rows{c.keepHeaders()}
 return nil
}

var relStored'''
assert s.count(a)==1;s=s.replace(a,b)
a='''			st.add(&c.st)
			c.st = RelStats{}'''
b='''   st.add(&c.st)
   c.st=RelStats{}
   c.dropHeaderLearn()'''
assert s.count(a)==1;s=s.replace(a,b)
a='''		g.cols[i] = &relColumn{r: ra, name: f.path + ": " + name, leaf: l, typ: to, form: relForm(to), codec: c.codec, help: x.help, eager: len(x.conj) == 0 || slices.Contains(x.conj[0].uses, i), last: -1, from: c.off, end: c.off + c.size, rows: group.rows, dictN: -1}'''
b=a+'''
  // The pinned immutable tree root and inode identify the exact source;
  // include the column geometry, never an unverified producer page index.
  g.cols[i].setupHeaders(&t.s.vols.plans,relHeaderKey{root:ra.r.root.commit,ino:ra.Info.Ino,fileSize:ra.Info.Size,off:c.off,size:c.size,rows:group.rows,codec:c.codec})'''
assert s.count(a)==1;s=s.replace(a,b)
s+='''
// Locally learned full header traversal, scoped to one exact immutable file
// identity and chunk geometry. No producer OffsetIndex is trusted for skipping.
type relHeaderKey struct{
 root [32]byte
 ino uint64
 fileSize,off,size,rows,codec int64
}
type relHeaderDir struct{pages []repPQPage}
const relHeaderPages=512
const relHeaderReserve=int64(64<<10)
func relHeaderSize(d *relHeaderDir)int64{if d==nil{return 0};return 128+int64(cap(d.pages))*128}
func(c *relColumn)setupHeaders(k *qpKnown,key relHeaderKey){
 // Admission only; the ordinary reader handles every other column.
 if key.size<16<<10||key.rows<512||key.root==([32]byte{}){return}
 c.headerCache,c.headerKey=k,key
 if d,ok:=qpKnownGet(k,&k.pageHeaders,key,relHeaderSize);ok&&d!=nil&&len(d.pages)>0{
  c.headerDir=d;return
 }
 c.headerCanLearn=true
}
func(c *relColumn)noteHeader(p *repPQPage){
 if !c.headerCanLearn{return}
 k:=c.headerCache
 if !c.headerReserved{
  k.mu.Lock()
  if k.pageBuilding>qpKnownBytes/8-relHeaderReserve{k.mu.Unlock();c.headerCanLearn=false;return}
  k.pageBuilding+=relHeaderReserve;k.mu.Unlock()
  c.headerReserved=true;c.headerLearn=make([]repPQPage,0,32)
 }
 if len(c.headerLearn)==relHeaderPages{c.dropHeaderLearn();return}
 c.headerLearn=append(c.headerLearn,*p)
}
func(c *relColumn)keepHeaders(){
 if c.headerReserved&&len(c.headerLearn)>=8{
  d:=&relHeaderDir{pages:c.headerLearn};k:=c.headerCache
  k.mu.Lock();qpKnownAdd(k,&k.pageHeaders,c.headerKey,d,relHeaderSize(d));k.mu.Unlock()
 }
 c.dropHeaderLearn()
}
func(c *relColumn)dropHeaderLearn(){
 if c.headerReserved{c.headerCache.mu.Lock();c.headerCache.pageBuilding-=relHeaderReserve;c.headerCache.mu.Unlock()}
 c.headerReserved,c.headerCanLearn=false,false;c.headerLearn=nil
}
'''
p.write_text(s)
