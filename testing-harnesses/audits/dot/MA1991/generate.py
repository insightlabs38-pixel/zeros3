from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) remoteRecall(');b=s.index('// RemoteCollectReport',a)
old=s[a:b]
i=old.index('		if err := s.space.spare(');j=old.index('\n\t}\n\treturn rep, nil',i)
body=old[i:j]
assert body.count('in, err := openPackScan(p.path)')==1
assert body.count('return rep,')==5
body=body.replace('in, err := openPackScan(p.path)','in, err := open()').replace('return rep,','return')
body='\n'.join(line[1:] if line.startswith('\t') else line for line in body.splitlines())
v=old[:i]+'''		if err := s.recallVerifiedPack(p, func() (io.ReadCloser, error) { return openPackScan(p.path) }); err != nil {
			return rep, err
		}'''+old[j:]
v+='''// recallVerifiedPack preserves the same publication rule for each reconstructed
// pack: spare check, whole bytes, fsync, verified pack ID, rename, directory sync.
func (s *Store) recallVerifiedPack(p packInfo, open func() (io.ReadCloser,error)) error {
'''+body+'''
 return nil
}

type restoreRecallMember struct {
 pack packInfo
 side remoteSidecar
}
type restoreRecallWindow struct {lo,hi int64}
type restoreRecallGroup struct {
 members []restoreRecallMember
 windows []restoreRecallWindow
}
func planRestoreRecallGroup(m []restoreRecallMember,size int64) []restoreRecallWindow {
 // Groups consisting of a lone pack or huge numbers of entries use stock.
 if len(m)<2 || len(m)>4096 || size<64<<10 { return nil }
 slices.SortFunc(m,func(a,b restoreRecallMember)int{ return cmp.Compare(a.side.Offset,b.side.Offset) })
 var want,fetch,prev,singles int64
 var windows []restoreRecallWindow
 for _,member:=range m {
  side:=member.side
  if side.Offset<prev||side.Offset<0||side.Size<=side.IndexOffset||side.IndexOffset<=packHeaderSize||
   side.ObjectSize!=m[0].side.ObjectSize||side.ObjectSHA256!=m[0].side.ObjectSHA256||side.Offset>side.ObjectSize-side.Size {return nil}
  lo,hi:=side.Offset+packHeaderSize,side.Offset+side.IndexOffset
  n:=hi-lo
  singles+=1+(n-1)/size
  if singles>4096{return nil}
  want+=n
  prev=side.Offset+side.Size
  for lo<hi {
   if len(windows)>0 {
    w:=&windows[len(windows)-1]
    if lo-w.hi<=4<<10&&lo-w.lo<size {
     end:=min(hi,w.lo+size)
     fetch+=end-w.hi
     w.hi,lo=end,end
     continue
    }
   }
   end:=lo+min(hi-lo,size)
   windows=append(windows,restoreRecallWindow{lo,end})
   fetch+=end-lo
   lo=end
  }
 }
 if int64(len(windows))>=singles || fetch-want>want/100 {return nil}
 return windows
}

type restoreRecallCursor struct {
 st *remoteStore
 side remoteSidecar
 upcoming []restoreRecallWindow
 current restoreRecallWindow
 buf []byte
}

func (c *restoreRecallCursor) read(p []byte,off int64)(int,error) {
 if off<c.current.lo||off>=c.current.hi {
  for len(c.upcoming)>0&&c.upcoming[0].hi<=off {c.upcoming=c.upcoming[1:]}
  if len(c.upcoming)==0||c.upcoming[0].lo>off {return 0,io.ErrUnexpectedEOF}
  w:=c.upcoming[0]
  if err:=c.st.readAt(c.side.Key,c.side.ObjectSize,c.buf[:w.hi-w.lo],w.lo,false);err!=nil {return 0,err}
  c.current=w
 }
 w:=c.current
 return copy(p,c.buf[off-w.lo:w.hi-w.lo]),nil
}

type restoreRecallPayload struct {
 cursor *restoreRecallCursor
 off,end int64
}
func (r *restoreRecallPayload) Read(p []byte)(int,error) {
 if r.off>=r.end{return 0,io.EOF}
 n,err:=r.cursor.read(p[:min(int64(len(p)),r.end-r.off)],r.off)
 r.off+=int64(n)
 return n,err
}
type restoreRecallInput struct {
 io.Reader
 io.Closer
}
func openRestoreRecallInput(p restoreRecallMember,c *restoreRecallCursor)(io.ReadCloser,error){
 f,err:=os.Open(p.pack.path)
 if err!=nil{return nil,err}
 var stub [packHeaderSize]byte
 if _,err=f.ReadAt(stub[:],0);err!=nil{f.Close();return nil,err}
 h,err:=stubPackHeader(stub[:])
 if err!=nil{f.Close();return nil,err}
 b:=p.side
 pay:=&restoreRecallPayload{cursor:c,off:b.Offset+packHeaderSize,end:b.Offset+b.IndexOffset}
 idx:=io.NewSectionReader(f,b.IndexOffset,b.Size-b.IndexOffset)
 return &restoreRecallInput{Reader:io.MultiReader(bytes.NewReader(h[:]),pay,idx),Closer:f},nil
}

// remoteRecallForRestore is only used for a newly constructed, unpublished
// restore directory. The standalone recall command keeps its old pack order
// and partial failure behavior.
func (s *Store) remoteRecallForRestore()(RemoteRecallReport,error){
 win:=min(remoteScanWindow,remoteMaxGetBytes)
 if win<64<<10||remoteIndexRemote {return s.remoteRecall(nil,true)}
 packs:=s.packSnap().packs
 groups:=map[string]*restoreRecallGroup{}
 for _,p:=range packs{
  b:=remoteBodyAt(p.path)
  if b==nil||!strings.HasPrefix(b.side.Key,"bundles/"){continue}
  g:=groups[b.side.Key]
  if g==nil {g=&restoreRecallGroup{};groups[b.side.Key]=g}
  g.members=append(g.members,restoreRecallMember{p,b.side})
 }
 for k,g:=range groups{
  g.windows=planRestoreRecallGroup(g.members,win)
  if len(g.windows)==0{delete(groups,k)}
 }
 if len(groups)==0{return s.remoteRecall(nil,true)}
 done:=make(map[string]bool,len(groups))
 var rep RemoteRecallReport
 for _,p:=range packs{
  b:=remoteBodyAt(p.path)
  if b==nil{continue}
  g:=groups[b.side.Key]
  if done[b.side.Key]{continue}
  if g!=nil {
   if remoteScanHeld.Add(win)<=remoteScanBudget{
    err:=s.recallRestoreGroup(g,b,win,&rep)
    if err!=nil{return rep,err}
    done[b.side.Key]=true
    continue
   }
   remoteScanHeld.Add(-win)
   delete(groups,b.side.Key)
  }
  rep.Packs++;rep.Bytes+=p.size
  if err:=s.recallVerifiedPack(p,func()(io.ReadCloser,error){return openPackScan(p.path)});err!=nil{return rep,err}
 }
 return rep,nil
}

func (s *Store) recallRestoreGroup(g *restoreRecallGroup,b *remoteBody,win int64,rep *RemoteRecallReport) error {
 defer remoteScanHeld.Add(-win)
 buf,_:=remoteScanBufs.Get().(*[]byte)
 if buf==nil||int64(cap(*buf))!=win {b:=make([]byte,win);buf=&b}
 if win==remoteScanWindow{defer remoteScanBufs.Put(buf)}
 rs,err:=remoteStoreFor(b.root)
 if err!=nil{return err}
 rs.noteObject(b.side)
 c:=restoreRecallCursor{st:rs,side:b.side,upcoming:g.windows,buf: *buf}
 for _,m:=range g.members{
  rep.Packs++;rep.Bytes+=m.pack.size
  if err=s.recallVerifiedPack(m.pack,func()(io.ReadCloser,error){return openRestoreRecallInput(m,&c)});err!=nil{return err}
 }
 return nil
}

'''
s=s[:a]+v+s[b:]
a=s.index('func restoreLocal(')
q=s.index('rr, err := s.remoteRecall(nil, true)',a)
s=s[:q]+s[q:].replace('rr, err := s.remoteRecall(nil, true)','rr, err := s.remoteRecallForRestore()',1)
p.write_text(s)
