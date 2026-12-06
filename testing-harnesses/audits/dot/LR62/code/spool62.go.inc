// Research-only spool selectors. Production candidate retains a single codec
// and retains the historical *logical* charge of 14+payload bytes per record.
const (
	lr62Fixed uint8=iota
	lr62FixedJoin
	lr62Delta
	lr62Tagged
	lr62TaggedFast
)
var lr62Mode uint8

func (s *repIXRefSpool) lr62Join(h,b []byte) error {
	if len(h)+len(b)<=len(s.lr62Write) {
		n:=copy(s.lr62Write[:],h)
		n+=copy(s.lr62Write[n:],b)
		m,e:=s.writer.Write(s.lr62Write[:n])
		if e!=nil{return e}
		if m!=n{return io.ErrShortWrite}
		return nil
	}
	for _,p:=range [][]byte{h,b}{
		n,e:=s.writer.Write(p)
		if e!=nil{return e}
		if n!=len(p){return io.ErrShortWrite}
	}
	return nil
}

func (s *repIXRefSpool) lr62Append(pos int64,stream,class uint8,b []byte) (err error) {
	delta:=uint64(pos)-uint64(max(s.last,0))
	h:=binary.AppendUvarint(s.lr62Header[:0],delta)
	if s.lr62Codec==lr62Delta {
		h=binary.AppendUvarint(append(h,stream,class),uint64(len(b)))
	}else if stream<8&&class==0&&len(b)<16{
		h=append(h,stream<<4|byte(len(b)))
	}else{
		h=binary.AppendUvarint(append(h,0x80,stream,class),uint64(len(b)))
	}
	if s.lr62Codec==lr62TaggedFast {
		err=s.lr62Join(h,b)
	}else{
		for _,part:=range [][]byte{h,b}{
			n,e:=s.writer.Write(part)
			if e!=nil{return e}
			if n!=len(part){return io.ErrShortWrite}
		}
	}
	if err!=nil{return err}
	s.size+=int64(14+len(b));s.last=pos;s.count++
	return nil
}

func (s *repIXRefSpool) lr62Payload(n int) []byte {
	if cap(s.buf)<n {s.buf=make([]byte,n)}else{s.buf=s.buf[:n]}
	return s.buf
}

func (s *repIXRefSpool) lr62Next() (repIXSpoolRef,error) {
	if s.lr62Codec==lr62TaggedFast {
		if q:=min(17,s.reader.Buffered());q>=2{
			p,e:=s.reader.Peek(q)
			if e==nil&&p[0]<128&&p[1]<128{
				n:=int(p[1]&15)
				if n+2<=len(p) {
					d:=int64(p[0])
					if d>math.MaxInt64-s.lr62Prev{return repIXSpoolRef{},repIXbad("reference position")}
					b:=s.lr62Payload(n)
					copy(b,p[2:2+n])
					sp:=p[1]>>4
					if _,e:=s.reader.Discard(2+n);e!=nil{return repIXSpoolRef{},e}
					s.lr62Prev+=d;s.readCount++
					return repIXSpoolRef{s.lr62Prev,sp,0,b},nil
				}
			}
		}
	}
	return s.lr62NextSlow()
}

func lr62Expected(err error)error{
	if err==io.EOF{return io.ErrUnexpectedEOF}
	return err
}
func (s *repIXRefSpool) lr62NextSlow() (repIXSpoolRef,error) {
	d,e:=binary.ReadUvarint(s.reader)
	if e!=nil{
		if s.readCount<s.count{e=lr62Expected(e)}
		return repIXSpoolRef{},e
	}
	if d>uint64(math.MaxInt64-s.lr62Prev){return repIXSpoolRef{},repIXbad("reference position")}
	var stream,class byte
	var n uint64
	head,e:=s.reader.ReadByte();if e!=nil{return repIXSpoolRef{},lr62Expected(e)}
	if s.lr62Codec==lr62Delta{
		stream=head
		class,e=s.reader.ReadByte();if e!=nil{return repIXSpoolRef{},lr62Expected(e)}
		n,e=binary.ReadUvarint(s.reader);if e!=nil{return repIXSpoolRef{},lr62Expected(e)}
	}else if head<128{
		stream,n=head>>4,uint64(head&15)
	}else{
		if head!=0x80{return repIXSpoolRef{},repIXbad("reference tag")}
		stream,e=s.reader.ReadByte();if e!=nil{return repIXSpoolRef{},lr62Expected(e)}
		class,e=s.reader.ReadByte();if e!=nil{return repIXSpoolRef{},lr62Expected(e)}
		n,e=binary.ReadUvarint(s.reader);if e!=nil{return repIXSpoolRef{},lr62Expected(e)}
	}
	if n>16<<20{return repIXSpoolRef{},repIXbad("reference record limit")}
	b:=s.lr62Payload(int(n))
	if _,e=io.ReadFull(s.reader,b);e!=nil{return repIXSpoolRef{},lr62Expected(e)}
	s.lr62Prev+=int64(d);s.readCount++
	return repIXSpoolRef{s.lr62Prev,stream,class,b},nil
}
