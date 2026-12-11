from pathlib import Path
p=Path(__file__).resolve().parent
q=p/'src/zeros3.go'
s=q.read_text()
def one(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b,1)
one('[3]sync.Pool // 128 KiB, 512 KiB, 2 MiB','[2]sync.Pool // 128 KiB, 512 KiB')
one('range [...]int64{128 << 10, 512 << 10, 2 << 20}', 'range [...]int64{128 << 10, 512 << 10}')
one('''	buf, _ := pool.Get().(*[]byte)
	if buf == nil || int64(cap(*buf)) != capBytes {''',''' var buf *[]byte
 if clipped != nil {
  // Prefer the already-resident full slab to warming another class.
  if full,_ := remoteScanBufs.Get().(*[]byte); full!=nil && int64(cap(*full))==win {
   buf,capBytes,clipped=full,win,nil
  }
 }
 if buf==nil{buf,_=pool.Get().(*[]byte)}
 if buf == nil || int64(cap(*buf)) != capBytes {''')
q.write_text(s)
t=(p.parent/'ma1236/receipt_test.go').read_text().replace('MA1236','MA1273').replace('123601','127301').replace('123602','127302').replace('123603','127303')
t=t.replace('"io"','"io"\n "runtime"')
t=t.replace('{512*k+1,4*m,2*m,2},{2*m,4*m,2*m,2}', '{512*k+1,4*m,4*m,-1},{2*m,4*m,4*m,-1}')
old='''bodies:=[][]byte{genRandomBytes(127301,768<<10),genRandomBytes(127302,1320<<10),genRandomBytes(127303,6<<20)}
 for i,body:=range bodies{_,e=s.PutObject("b",fmt.Sprintf("k%d",i),body,"application/octet-stream",nil);mustOK(t,e);s.sealSegments()}'''
assert t.count(old)==1
t=t.replace(old,'''bodies:=[][]byte{genRandomBytes(127301,768<<10),genRandomBytes(127302,768<<10),genRandomBytes(127303,1320<<10),genRandomBytes(127304,6<<20)}
 for i,body:=range bodies{
  _,e=s.PutObject("b",fmt.Sprintf("k%d",i),body,"application/octet-stream",nil);mustOK(t,e);s.sealSegments()
  if i==1{
   rr,e:=s.reachabilityScan(false,nil);mustOK(t,e)
   _,e=s.repack(rr,repackOptions{MaxLivePercent:100,TargetBytes:256<<10,ConsolidateBelow:850<<10,ConsolidateMin:2});mustOK(t,e)
  }
 }''')
t=t.replace(' for _,pk:=range s.packSnap().packs{',' runtime.GC();runtime.GC()\n for _,shortPass:=range []bool{true,false}{\n for _,pk:=range s.packSnap().packs{\n if (pk.size<=512<<10)!=shortPass{continue}')
t=t.replace('if size<=128<<10{want=128<<10}else if size<=512<<10{want=512<<10}else if size<=2<<20{want=2<<20}','if size<=128<<10{want=128<<10}else if size<=512<<10{want=512<<10}')
t=t.replace('if int64(cap(*f.cur.buf))!=want || f.cur.charge!=remoteScanWindow','if (int64(cap(*f.cur.buf))!=want&&int64(cap(*f.cur.buf))!=remoteScanWindow) || f.cur.charge!=remoteScanWindow')
t=t.replace('exercised[want]++','exercised[int64(cap(*f.cur.buf))]++')
t=t.replace('if exercised[2<<20]<1 || exercised[4<<20]<1','}\n if exercised[512<<10]<1 || exercised[4<<20]<1')
(p/'src/ma1273_test.go').write_text(t)
