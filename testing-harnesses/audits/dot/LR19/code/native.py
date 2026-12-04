from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
mode=sys.argv[3] if len(sys.argv)>3 else 'memo'
assert mode in {'memo','nonmemo'}
def repl(a,b,n=1):
 global s
 assert s.count(a)==n,(s.count(a),a[:150])
 s=s.replace(a,b)
def within(start,end,a,b,n=1):
 global s
 i=s.index(start); j=s.index(end,i+len(start))
 q=s[i:j]
 assert q.count(a)==n,(q.count(a),a[:80],start)
 s=s[:i]+q.replace(a,b)+s[j:]
repl('''func parseRepDesc(b []byte) (*repDesc, int, error) {
	size, n, err := repMinUvarint(b)''','''func parseRepDesc(b []byte) (*repDesc, int, error) { return parseRepDescView(b, true) }

// parseRepDescView validates the same native fields regardless of whether
// the caller wants materialized references or only a verified wire span.
func parseRepDescView(b []byte, materialize bool) (*repDesc, int, error) {
	size, n, err := repMinUvarint(b)''')
within('func parseRepDescView','func (d *repDesc) computeOffsets','''	d := &repDesc{Size: int64(size), Refs: make([]repChunkRef, 0, count)}''','''	var d *repDesc
	var sum uint64
	var zeroLength bool
	if materialize {
		d = &repDesc{Size: int64(size), Refs: make([]repChunkRef, 0, count)}
	}''')
within('func parseRepDescView','func (d *repDesc) computeOffsets','''		copy(r.SHA[:], b[pos:])''','''		if materialize { copy(r.SHA[:], b[pos:]) }''')
within('func parseRepDescView','func (d *repDesc) computeOffsets','''		r.Len = uint32(l)
		d.Refs = append(d.Refs, r)
	}
	if err := d.validate(); err != nil {''','''		if materialize {
			r.Len = uint32(l)
			d.Refs = append(d.Refs, r)
		} else {
			sum += l
			zeroLength = zeroLength || l == 0
		}
	}
	if !materialize {
		// Match repDesc.validate's ordering. Upper length and reference
		// caps have already been proved by the shared parser above.
		if size <= repDirectMax {
			return nil, 0, fmt.Errorf("%w: virtual component of %d bytes", errRepDescriptor, size)
		}
		if count < 2 { return nil, 0, fmt.Errorf("%w: %d refs", errRepDescriptor, count) }
		if zeroLength { return nil, 0, fmt.Errorf("%w: chunk length 0", errRepDescriptor) }
		if sum != size { return nil, 0, fmt.Errorf("%w: refs sum to %d, size says %d",errRepDescriptor,sum,size) }
		return nil,pos,nil
	}
	if err := d.validate(); err != nil {''')
repl('''	Descs        map[[32]byte]*repDesc
}

const (
	repRootMagic''','''	Descs        map[[32]byte]*repDesc
	readOnlyDesc *repRootDescIndex // only request-cache roots use this layout
}

// repRootDescIndex owns the immutable validated root bytes and absolute
// positions of their sorted full digests. The first digest byte routes an
// exact binary search; it is not a fingerprint or a proof.
type repRootDescIndex struct {
	body []byte
	rows []uint32
	prefix [257]uint32
}

func (x *repRootDescIndex) finish() {
	at:=0
	for i:=0;i<256;i++ {
		x.prefix[i]=uint32(at)
		for at<len(x.rows) && int(x.body[x.rows[at]])==i {at++}
	}
	x.prefix[256]=uint32(at)
}

func (x *repRootDescIndex) offset(id [32]byte) (uint32,bool) {
	lo,hi:=int(x.prefix[id[0]]),int(x.prefix[int(id[0])+1])
	for lo<hi {
		m:=lo+(hi-lo)/2
		at:=x.rows[m]
		c:=bytes.Compare(id[:],x.body[at:at+32])
		if c==0{return at+32,true}
		if c<0{hi=m}else{lo=m+1}
	}
	return 0,false
}

const (
	repRootMagic''')
repl('''func unmarshalRepRoot(b []byte) (*repRoot, error) {
	if len(b)''','''func unmarshalRepRoot(b []byte) (*repRoot, error) {return unmarshalRepRootView(b,false)}

// When requestOnly is true, b belongs exclusively to this parser and can be
// retained immutably. Maintenance, build and portable paths still use Descs.
func unmarshalRepRootView(b []byte, requestOnly bool) (*repRoot, error) {
	if len(b)''')
within('func unmarshalRepRootView','// ---- root storage','''	r.Descs = make(map[[32]byte]*repDesc, min(nd, 4096))
	var prev''','''	if requestOnly && nd>=128 {
		r.readOnlyDesc=&repRootDescIndex{body:body[:len(body):len(body)], rows:make([]uint32,0,min(nd,4096))}
	} else {
		r.Descs = make(map[[32]byte]*repDesc, min(nd, 4096))
	}
	var prev''')
within('func unmarshalRepRootView','// ---- root storage','''		prev = id
		d, used, err := parseRepDesc(body[pos:])''','''		prev = id
		if x:=r.readOnlyDesc;x!=nil {
			_, used, err:=parseRepDescView(body[pos:],false)
			if err!=nil{return nil,err}
			x.rows=append(x.rows,uint32(pos-32))
			pos+=used
			continue
		}
		d, used, err := parseRepDesc(body[pos:])''')
within('func unmarshalRepRootView','// ---- root storage','''	return r, nil
}''','''	if x:=r.readOnlyDesc;x!=nil {x.finish()}
	return r, nil
}''')
repl('''func (s *Store) loadRepRoot(manifestUUID string) (*repRoot, error) {
	f, err''','''func (s *Store) loadRepRoot(manifestUUID string) (*repRoot, error) {
	return s.loadRepRootView(manifestUUID,false)
}

func (s *Store) loadRepRootView(manifestUUID string, requestOnly bool) (*repRoot, error) {
	f, err''')
within('func (s *Store) loadRepRootView','// retireRepRoot','r, err := unmarshalRepRoot(data)','r, err := unmarshalRepRootView(data,requestOnly)')
repl('''base  func([32]byte) *repDesc
	mem''','''base  func([32]byte) *repDesc
	reqRoot *repRequestRootView
	mem''')
repl('''func (src *storeRepSource) desc(id [32]byte) *repDesc {''','''// Request-local descriptor materialization stays within the existing source
// mutex. Cheap size/role checks only read immutable validated bytes.
type repRequestRootView struct {
	index *repRootDescIndex
	lastID [32]byte
	last *repDesc
}

func (src *storeRepSource) descriptorPresent(id [32]byte) bool {
	if v:=src.reqRoot;v!=nil {
		if _,ok:=v.index.offset(id);ok{return true}
	}
	return src.desc(id)!=nil
}

func (src *storeRepSource) descForRead(id [32]byte) (*repDesc,error) {
	if v:=src.reqRoot;v!=nil {
		if v.last!=nil&&v.lastID==id{return v.last,nil}
		if at,ok:=v.index.offset(id);ok{
			d,_,err:=parseRepDesc(v.index.body[at:])
			if err!=nil{return nil,err}
			v.lastID,v.last=id,d
			return d,nil
		}
	}
	return src.desc(id),nil
}

func (src *storeRepSource) desc(id [32]byte) *repDesc {''')
if mode=='nonmemo':
 repl('''		if v.last!=nil&&v.lastID==id{return v.last,nil}
''','')
 repl('''			v.lastID,v.last=id,d
''','')
within('func (src *storeRepSource) DirectVerified','func (src *storeRepSource) Size','src.desc(id) == nil','!src.descriptorPresent(id)')
within('func (src *storeRepSource) Size','func (src *storeRepSource) Prefetch','''	if d := src.desc(id); d != nil {''','''	if v:=src.reqRoot;v!=nil {
		if at,ok:=v.index.offset(id);ok {
			n,_:=binary.Uvarint(v.index.body[at:])
			return int64(n),nil
		}
	}
	if d := src.desc(id); d != nil {''')
within('func (src *storeRepSource) Prefetch','func (src *storeRepSource) ReadAt','src.desc(id) == nil','!src.descriptorPresent(id)')
within('func (src *storeRepSource) Prefetch','func (src *storeRepSource) ReadAt','src.desc(id) != nil','src.descriptorPresent(id)')
within('func (src *storeRepSource) ReadAt','// ----','''	d := src.desc(id)
	if d == nil {''','''	d, lookupErr := src.descForRead(id)
	if lookupErr!=nil{return 0,lookupErr}
	if d == nil {''')
within('func (s *Store) repOpenReader','func (s *Store) repOpenRootReader','root, err = s.loadRepRoot(man.ManifestUUID)','root, err = s.loadRepRootView(man.ManifestUUID,true)')
within('func (s *Store) repOpenRootReader','func (s *Store) repOpenEnvReader','''	src := s.newRepSource(root.Descs, nil)
''','''	src := s.newRepSource(root.Descs, nil)
	if index:=root.readOnlyDesc;index!=nil{src.reqRoot=&repRequestRootView{index:index}}
''')
# Read-only views are internal to Store GET. Protect future refactors from
# accidentally emitting an empty descriptor list from that private view.
within('func (r *repRoot) marshal','func unmarshalRepRoot','''	if len(r.ManifestUUID)''','''	if r.readOnlyDesc!=nil{return nil,fmt.Errorf("%w: cannot marshal request-only root view",errRepDescriptor)}
	if len(r.ManifestUUID)''')
Path(sys.argv[2]).write_text(s)
