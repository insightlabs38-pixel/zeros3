// FileTreeReadSpan selects an ordinary byte interval of a pinned file.
type FileTreeReadSpan struct{Offset,Length int64}
type ftRangePiece struct{off int64;dst []byte}

// ReadRanges fills dst with the concatenation of sorted, nonoverlapping spans.
// All input geometry is checked before output is written. On a data read error
// some destination bytes may already have been filled, as with ReadAt. The
// caller owns and sizes dst; no full-file materialization or unselected-data
// verification is implied. Repeated reads of a touched source chunk can be
// gathered through the existing verified serving path in one extent window.
func(f *FileTreeFileReader)ReadRanges(dst []byte,spans []FileTreeReadSpan)error{
 var end,total int64
 for i,p:=range spans{
  if p.Offset<0||p.Length<0||p.Offset>f.Info.Size||p.Length>f.Info.Size-p.Offset||i>0&&p.Offset<end||p.Length>int64(len(dst))-total{return ftErr("readranges",f.Info.Path,syscall.EINVAL)}
  end=p.Offset+p.Length;total+=p.Length
 }
 if total!=int64(len(dst)){return ftErr("readranges",f.Info.Path,syscall.EINVAL)}
 if total==0{return nil}
 if f.feed!=nil{at:=int64(0);for _,p:=range spans{if p.Length==0{continue};n,e:=f.ReadAt(dst[at:at+p.Length],p.Offset);if e!=nil||int64(n)!=p.Length{return errors.Join(e,io.ErrUnexpectedEOF)};at+=p.Length};return nil}
 var group []ftRangePiece;win:=int64(-1);at:=int64(0)
 flush:=func()error{e:=f.readRangeWindow(group);group=group[:0];return e}
 for _,p:=range spans{for p.Length>0{w:=p.Offset/ftReadWindow;if w!=win||len(group)>=4096{if e:=flush();e!=nil{return e};win=w};n:=min(p.Length,ftReadWindow-p.Offset%ftReadWindow);group=append(group,ftRangePiece{p.Offset,dst[at:at+n]});p.Offset+=n;p.Length-=n;at+=n}}
 return flush()
}
func(f *FileTreeFileReader)readRangeWindow(req []ftRangePiece)error{
 if len(req)==0{return nil};defer f.r.st.s.beginRead()()
 ext,e:=f.r.st.view.extents(f.Info.Ino,req[0].off,req[len(req)-1].off+int64(len(req[len(req)-1].dst)));if e!=nil{return e}
 for i:=1;i<len(ext);i++{if ext[i].start()<ext[i-1].end{return fmt.Errorf("%w: overlapping extents",errFileTreeNode)}}
 for _,x:=range ext{if x.flags==ftWoven{for _,p:=range req{if e=f.r.st.view.readAt(f.Info.Ino,p.dst,p.off);e!=nil{return e}};return nil}}
 var want []ftPart;sm:=&servedManifest{};var base,clen int64;var last [32]byte;j:=0
 for _,p:=range req{clear(p.dst);end:=p.off+int64(len(p.dst));for j<len(ext)&&ext[j].end<=p.off{j++};for k:=j;k<len(ext)&&ext[k].start()<end;k++{
  x:=&ext[k];lo,hi:=max(p.off,x.start()),min(end,x.end);if lo>=hi{continue};dst:=p.dst[lo-p.off:hi-p.off];in:=lo-x.start()
  if x.flags==ftInline{copy(dst,x.data[in:in+int64(len(dst))]);continue};in+=x.off
  if x.clen<=0||in<0||in>x.clen||int64(len(dst))>x.clen-in{return fmt.Errorf("%w: gathered chunk extent",errFileTreeNode)}
  if n:=len(want);len(sm.ends)==0||x.sum!=last||in>math.MaxInt64-base||base+in<want[n-1].at+int64(len(want[n-1].dst)){
   if base>math.MaxInt64-clen||base+clen>math.MaxInt64-x.clen{return fmt.Errorf("%w: range plan overflow",errFileTreeNode)}
   base+=clen;last,clen=x.sum,x.clen;sm.sums,sm.ends=append(sm.sums,x.sum[:]...),append(sm.ends,base+clen)
  }
  want=append(want,ftPart{base+in,dst})
 }}
 if len(want)==0{return nil};if e=f.r.st.s.ftReadPieces(want,sm,base+clen);e!=nil{return fmt.Errorf("tree: reading file data: %w",e)};return nil
}
