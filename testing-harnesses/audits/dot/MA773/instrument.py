from pathlib import Path
p=Path(__file__).parent/'source'/'zeros3.go';s=p.read_text()
a=s.index('func nsValidatePage(')
b=s.index('func (p nsPage) restart(',a)
inc=s[a:b].replace('func nsValidatePage(','func ma773OldValidate(',1)
new='''var ma773Tail,ma773CachedSep bool

func nsValidatePage(b,first,next []byte) error {
	if ma773Tail || ma773CachedSep {
		return ma773TailValidate(b,first,next)
	}
	return ma773OldValidate(b,first,next)
}

func ma773TailValidate(b,first,next []byte) error {
	p,err:=nsParsePage(b)
	if err!=nil { return err }
	want:=uint64(binary.LittleEndian.Uint32(b[len(b)-8:]))
	nr:=len(p.restarts)/4
	var key []byte
	sep:=-1
	rows:=0
	for pos:=0;pos<len(p.rows);rows++{
		at:=pos
		b:=p.rows[pos:]
		shared,n1:=binary.Uvarint(b)
		if n1<1{return errNSCorrupt}
		suffix,n2:=binary.Uvarint(b[n1:])
		if n2<1{return errNSCorrupt}
		plen,n3:=binary.Uvarint(b[n1+n2:])
		hdr:=n1+n2+n3
		if n3<1||shared>uint64(len(key))||suffix>uint64(len(b)-hdr)||plen>uint64(len(b)-hdr)-suffix{
			return errNSCorrupt
		}
		if rows%nsRestartEvery==0 {
			r:=rows/nsRestartEvery
			if r>=nr||p.restart(r)!=at||shared!=0{return errNSCorrupt}
		}
		cut:=int(shared)
		tail:=b[hdr:hdr+int(suffix)]
		// Equal prefixes contribute nothing to the comparator; this must
		// happen before appending overwrites the previous tail.
		if rows>0 && bytes.Compare(key[cut:],tail)>=0{return errNSCorrupt}
		key=append(key[:cut],tail...)
		if !ma773CachedSep||sep>=cut {
			sep=bytes.IndexByte(key,0)
		}
		if sep<0 { sep=bytes.IndexByte(key,0) }
		if sep<0||rows==0&&!bytes.Equal(key,first){return errNSCorrupt}
		pos+=hdr+int(suffix)+int(plen)
	}
	if rows==0||uint64(rows)!=want||nr!=(rows+nsRestartEvery-1)/nsRestartEvery||(next!=nil&&bytes.Compare(key,next)>=0) {return errNSCorrupt}
	return nil
}

'''
p.unlink();p.write_text(s[:a]+new+inc+s[b:])
