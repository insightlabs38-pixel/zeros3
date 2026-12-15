from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
k=s.index('func (s *Store) nsAdopt(')
j=s.index('\n\tblocks, err := journalBlockHashes',k)
x='''	wg.Go(func() {
		if fileErr = verify(); fileErr == nil {
			fileErr = g.check()
		}
	})'''
q=s[k:j]
assert q.count(x)==1
q=q.replace(x,'''	wg.Go(func() {
		if ma3764On && g.cache!=nil && g.cache.limit==0 {
			ma3764Hits.Add(1)
			fileErr=g.ma3764Verify()
		} else if fileErr=verify();fileErr==nil{
			fileErr=g.check()
		}
	})''')
helper='''func (g *nsGen) ma3764Verify() error {
	fi,e:=g.f.Stat()
	if e!=nil{return e}
	body:=fi.Size()-sha256.Size
	if body<0{return errors.New("namespace generation: unable to read complete body")}
	h:=sha256.New()
	buf:=make([]byte,0,64<<10)
	var gap []byte
	var off int64
	readGap:=func(end int64) bool {
		if end==off{return true}
		if end<off{return false}
		if gap==nil{gap=make([]byte,32<<10)}
		n,e:=io.CopyBuffer(h,io.NewSectionReader(g.f,off,end-off),gap)
		if e!=nil||n!=end-off{return false}
		off=end
		return true
	}
	obj,hist:=g.tables()
	rows:=[2]int{}
	count:=map[string]int{}
	var content error
	var scratch []byte
	for _,t:=range []*nsTable{obj,hist}{
		for i:=range t.pages(){
			p:=int64(t.dir.Off[i])
			n:=int(t.dir.Len[i])
			if n<0||p>body-int64(n)||!readGap(p){return errors.New("namespace generation: unable to read complete body")}
			if cap(buf)<n{buf=make([]byte,n)}
			buf=buf[:n]
			if got,e:=g.f.ReadAt(buf,p);e!=nil||got!=n{return errors.New("namespace generation: unable to read complete body")}
			h.Write(buf)
			off=p+int64(n)
			if content!=nil{continue}
			if len(buf)<12||crc32.Checksum(buf[:len(buf)-4],castagnoliTable)!=binary.LittleEndian.Uint32(buf[len(buf)-4:]){content=errNSCorrupt;continue}
			var next []byte
			if i+1<t.pages(){next=t.firstKey(i+1)}
			content=nsValidatePage(buf,t.firstKey(i),next)
			if content==nil{
				seen,e:=nsCheckRows(buf,t.hist,g.strs,&scratch,count)
				rows[btoi(t.hist)]+=seen
				content=e
			}
		}
	}
	if !readGap(body){return errors.New("namespace generation: unable to read complete body")}
	var want [sha256.Size]byte
	if _,e:=g.f.ReadAt(want[:],body);e!=nil||!bytes.Equal(want[:],h.Sum(nil)){return errors.New("namespace generation: checksum mismatch")}
	if content!=nil{return content}
	if rows[0]!=obj.dir.Rows||rows[1]!=hist.dir.Rows{return errors.New("namespace generation: row counts disagree with the pages")}
	for _,b:=range g.meta.Buckets{
		if count[b.Name]!=b.Count{return fmt.Errorf("namespace generation: bucket %q has %d rows, the trailer says %d",b.Name,count[b.Name],b.Count)}
		delete(count,b.Name)
	}
	if len(count)!=0{return errors.New("namespace generation: rows for an unknown bucket")}
	return nil
}

'''
b.write_text(s[:k]+helper+q+s[j:])
