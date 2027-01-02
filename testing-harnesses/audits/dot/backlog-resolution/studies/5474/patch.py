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
  k.mu.Lock();qpKnownAdd(k,&k.pageHeaders,c.headerKey,d,relHeaderSize(d));k.pageBuilding-=extra;k.mu.Unlock()
 }
 c.dropHeaderLearn()
}
func(c *relColumn)dropHeaderLearn(){
 if c.headerReserved{c.headerCache.mu.Lock();c.headerCache.pageBuilding-=relHeaderReserve;c.headerCache.mu.Unlock()}
 c.headerReserved,c.headerCanLearn=false,false;c.headerLearn=nil
}
'''
a=''' pageHeaders [2]map[relHeaderKey]*relHeaderDir
 pageBuilding'''
b=''' pageHeaders [2]map[relHeaderKey]*relHeaderDir
 pageAliases [2]map[relHeaderKey]relHeaderKey
 pageBuilding'''
assert s.count(a)==1;s=s.replace(a,b)
a='''  k.pageHeaders=[2]map[relHeaderKey]*relHeaderDir{nil,k.pageHeaders[0]}
  k.sketch'''
b='''  k.pageHeaders=[2]map[relHeaderKey]*relHeaderDir{nil,k.pageHeaders[0]}
  k.pageAliases=[2]map[relHeaderKey]relHeaderKey{nil,k.pageAliases[0]}
  k.sketch'''
assert s.count(a)==1;s=s.replace(a,b)
a=''' g.cols[i].setupHeaders(&t.s.vols.plans,relHeaderKey{root:ra.r.root.commit,ino:ra.Info.Ino,fileSize:ra.Info.Size,off:c.off,size:c.size,rows:group.rows,codec:c.codec})'''
b=''' g.cols[i].setupTreeHeaders(&t.s.vols.plans,ra,relHeaderKey{root:ra.r.root.commit,ino:ra.Info.Ino,fileSize:ra.Info.Size,off:c.off,size:c.size,rows:group.rows,codec:c.codec},&q.x.leaves[leaf].t)'''
assert s.count(a)==1;s=s.replace(a,b)
a=''' root [32]byte
 ino uint64
 fileSize,off,size,rows,codec int64'''
b=''' root [32]byte
 ino uint64
 fileSize,off,size,rows,codec int64
 content bool'''
assert s.count(a)==1;s=s.replace(a,b)
s+='''
// relHeaderContent identifies the exact column bytes using immutable clipped
// extent identity; unlike a file-name key this survives unrelated tree edits.
// Keep absolute file offset and file size because cached page offsets are
// absolute. Unknown, sparse, woven or incomplete geometry remains root-bound.
func relHeaderContent(fr *FileTreeFileReader,key relHeaderKey,t *selType)(relHeaderKey,bool){
 if key.off<0||key.size<=0||key.size>fr.Info.Size||key.off>fr.Info.Size-key.size{return key,false}
 end,at:=key.off+key.size,key.off
 defer fr.r.st.s.beginRead()()
 prefix:=ftKey(fr.Info.Ino,ftKindExtent)
 it:=fr.r.st.view.iter(ftExtentKey(fr.Info.Ino,key.off+1))
 var ext []ftExt
 for it.next()&&strings.HasPrefix(it.key,prefix){
  x,e:=ftDecodeExtent(it.key,it.val);if e!=nil{return key,false}
  if x.start()>=end{break}
  // FileTreeFileReader.composeInput().rows clips inline extents without
  // carrying their data. Restrict alias identity to real chunk references.
  if x.flags!=ftChunk&&x.flags!=ftChunkOp{return key,false}
  if len(ext)>=1024{return key,false} // admission bound; root key remains available
  x=clipExt(x,max(x.start(),key.off),min(x.end,end))
  if x.start()!=at||x.n<=0||x.end>end||x.off<0||x.clen<=0||x.n>x.clen||x.off>x.clen-x.n{return key,false}
  at=x.end;ext=append(ext,x)
 }
 if it.err()!=nil||at!=end{return key,false}
 in:=&composeInput{rows:func(a,b int64)([]ftExt,error){if a!=key.off||b!=key.size{return nil,errPQDamaged};return ext,nil}}
 d,ok:=factsKeyOf(in,key.off,key.size,key.codec,key.rows,t);if !ok{return key,false}
 // Also retain complete referenced chunk lengths. Do not treat malformed or
 // merely differently interpreted extent metadata as a byte identity.
 h:=sha256.New();h.Write(d[:])
 var buf [8]byte
 for _,x:=range ext{binary.LittleEndian.PutUint64(buf[:],uint64(x.clen));h.Write(buf[:])}
 h.Sum(d[:0])
 key.root,key.ino,key.content=d,0,true
 return key,true
}
func relHeaderAliasSize(relHeaderKey)int64{return 192}
func(c *relColumn)setupTreeHeaders(k *qpKnown,fr *FileTreeFileReader,key relHeaderKey,t *selType){
 if key.size<16<<10||key.rows<512||key.root==([32]byte{}){return}
 // Existing warm root-bound directory or alias takes the short route.
 if d,ok:=qpKnownGet(k,&k.pageHeaders,key,relHeaderSize);ok&&d!=nil&&len(d.pages)>0{
  c.headerCache,c.headerKey,c.headerDir=k,key,d;return
 }
 if alias,ok:=qpKnownGet(k,&k.pageAliases,key,relHeaderAliasSize);ok{
  c.setupHeaders(k,alias);return
 }
 if alias,ok:=relHeaderContent(fr,key,t);ok{
  k.mu.Lock()
  qpKnownAdd(k,&k.pageAliases,key,alias,relHeaderAliasSize(alias))
  k.mu.Unlock()
  c.setupHeaders(k,alias);return
 }
 c.setupHeaders(k,key)
}
'''

a=''' pageBuilding int64 // transient complete-directory learners, separately bounded'''
b=''' pageBuilding int64 // transient complete-directory learners, separately bounded
 pageExpanding int64 // transient compact-directory expansion, same global budget'''
assert s.count(a)==1;s=s.replace(a,b)
a=''' headerDir *relHeaderDir
 headerAt int'''
b=''' headerDir *relHeaderDir
 headerExpanded []repPQPage
 headerExpandCharge int64
 headerAt int'''
assert s.count(a)==1;s=s.replace(a,b)
a=''' if d:=c.headerDir;d!=nil&&c.headerAt<len(d.pages){
  p:=&d.pages[c.headerAt]'''
b=''' if d:=c.headerDir;d!=nil{
  if d.wire!=nil&&c.headerExpanded==nil&&!c.expandHeaderDir(d){c.headerDir=nil}
 }
 if d:=c.headerDir;d!=nil&&c.headerAt<d.n{
  pages:=d.pages;if d.wire!=nil{pages=c.headerExpanded}
  p:=&pages[c.headerAt]'''
assert s.count(a)==1;s=s.replace(a,b)
a='''type relHeaderDir struct{pages []repPQPage}'''
b='''type relHeaderDir struct{pages []repPQPage;wire []byte;n int}'''
assert s.count(a)==1;s=s.replace(a,b)
s=s.replace('return 128+int64(cap(d.pages))*128','return 128+int64(cap(d.pages))*128+int64(cap(d.wire))')
s=s.replace('len(d.pages)>0','d.n>0')
s=s.replace('if k.pageBuilding>qpKnownBytes/8-relHeaderReserve','if k.pageBuilding+k.pageExpanding>qpKnownBytes/8-relHeaderReserve')
a='''  d:=&relHeaderDir{pages:c.headerLearn};k:=c.headerCache'''
b='''  d:=&relHeaderDir{pages:c.headerLearn,n:len(c.headerLearn)}
  k:=c.headerCache
  var extra int64
  if d.n>=32{
   const encodeReserve=int64(128<<10)
   k.mu.Lock()
   if k.pageBuilding+k.pageExpanding<=qpKnownBytes/8-encodeReserve{k.pageBuilding+=encodeReserve;extra=encodeReserve}
   k.mu.Unlock()
   if extra!=0{
    if wire,e:=relPackHeaders(c.headerKey.off,d.pages);e==nil&&cap(wire)*2<=d.n*64{
     d.wire=wire;d.pages=nil
    }
   }
  }'''
assert s.count(a)==1;s=s.replace(a,b)
a='''func(c *relColumn)dropHeaderLearn(){
 if c.headerReserved'''
b='''func(c *relColumn)dropHeaderLearn(){
 if c.headerExpandCharge!=0{
  // Group completion/close: asynchronous fetches hold copied headers
  // rather than borrowing from this expanded array.
  c.headerExpanded=nil;c.pages=nil
  c.headerCache.mu.Lock();c.headerCache.pageExpanding-=c.headerExpandCharge;c.headerCache.mu.Unlock()
  c.headerExpandCharge=0
 }
 if c.headerReserved'''
assert s.count(a)==1;s=s.replace(a,b)
a='''\th, f := q.h, &relFetch{done: make(chan struct{})}
\tq.got = f
'''
b=a+''' if c.headerExpandCharge!=0{copy:=*h;h=&copy}
'''
assert s.count(a)==1;s=s.replace(a,b)
# Frozen compact codec reference is copied into this generator below.
s+='''
func relPackHeaders(base int64, pages []repPQPage) ([]byte, error) {
	b := binary.AppendUvarint(nil, uint64(len(pages)))
	at := base
	for _, p := range pages {
		if p.Off < at || p.HdrLen < 1 || p.Comp < 0 || p.Off > math.MaxInt64-int64(p.HdrLen)-int64(p.Comp) {
			return nil, fmt.Errorf("bad geometry")
		}
		b = binary.AppendUvarint(b, uint64(p.Off-at))
		b = binary.AppendUvarint(b, uint64(p.HdrLen))
		var flags byte
		if p.HasCRC {
			flags |= 1
		}
		if p.IsComp {
			flags |= 2
		}
		if p.HasStats {
			flags |= 4
		}
		b = append(b, flags)
		b = binary.LittleEndian.AppendUint32(b, uint32(p.CRC))
		for _, v := range []int32{p.Type, p.Uncomp, p.Comp, p.NumValues, p.Enc, p.DefEnc, p.RepEnc, p.NumNulls, p.NumRows, p.DefLen, p.RepLen} {
			b = binary.AppendVarint(b, int64(v))
		}
		at = p.End()
	}
	return b, nil
}
func relUnpackHeaders(base, end int64, b []byte, dst []repPQPage) ([]repPQPage, error) {
	bad := fmt.Errorf("compact header directory")
	count, n := binary.Uvarint(b)
	if n <= 0 || count > 512 || count > uint64(len(b))/8 || base < 0 || end < base {
		return nil, bad
	}
	b = b[n:]
	dst = dst[:0]
	at := base
	for i := uint64(0); i < count; i++ {
		gap, n := binary.Uvarint(b)
		if n <= 0 || gap > uint64(end-at) {
			return nil, bad
		}
		b = b[n:]
		off := at + int64(gap)
		h, n := binary.Uvarint(b)
		if n <= 0 || h == 0 || h > uint64(end-off) || h > uint64(math.MaxInt) {
			return nil, bad
		}
		b = b[n:]
		if len(b) < 5 || b[0]&^7 != 0 {
			return nil, bad
		}
		flags := b[0]
		p := repPQPage{Off: off, HdrLen: int(h), HasCRC: flags&1 != 0, IsComp: flags&2 != 0, HasStats: flags&4 != 0, CRC: int32(binary.LittleEndian.Uint32(b[1:]))}
		b = b[5:]
		fields := []*int32{&p.Type, &p.Uncomp, &p.Comp, &p.NumValues, &p.Enc, &p.DefEnc, &p.RepEnc, &p.NumNulls, &p.NumRows, &p.DefLen, &p.RepLen}
		for _, f := range fields {
			v, n := binary.Varint(b)
			if n <= 0 || v < math.MinInt32 || v > math.MaxInt32 {
				return nil, bad
			}
			*f = int32(v)
			b = b[n:]
		}
		if p.Comp < 0 || p.NumValues <= 0 || int64(p.Comp) > end-p.PayloadOff() {
			return nil, bad
		}
		at = p.End()
		dst = append(dst, p)
	}
	if len(b) != 0 {
		return nil, bad
	}
	return dst, nil
}

func(c *relColumn)expandHeaderDir(d *relHeaderDir)bool{
 if d.n<1||d.n>relHeaderPages{return false}
 count,n:=binary.Uvarint(d.wire);if n<=0||count!=uint64(d.n){return false}
 charge:=int64(128+d.n*128);k:=c.headerCache
 k.mu.Lock()
 if charge>qpKnownBytes/8||k.pageBuilding+k.pageExpanding>qpKnownBytes/8-charge{k.mu.Unlock();return false}
 k.pageExpanding+=charge;k.mu.Unlock()
 pages,e:=relUnpackHeaders(c.headerKey.off,c.headerKey.off+c.headerKey.size,d.wire,make([]repPQPage,0,d.n))
 if e!=nil||len(pages)!=d.n{k.mu.Lock();k.pageExpanding-=charge;k.mu.Unlock();return false}
 c.headerExpanded,c.headerExpandCharge=pages,charge;return true
}
'''
p.write_text(s)
