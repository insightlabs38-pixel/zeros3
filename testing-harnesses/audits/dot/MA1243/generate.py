from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1237/src/ma1237_test.go').read_text().replace('MA1237','MA1243').replace('ma1237','ma1243')
def one(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b,1)
one('"encoding/hex"','"encoding/binary"\n"encoding/hex"')
s=s.replace('"strings"\n','"path/filepath"\n')
one('started                           time.Time','started time.Time\n delay time.Duration')
one('defer t.live.Add(-1)','''defer t.live.Add(-1)
   if t.delay>0{
    timer:=time.NewTimer(t.delay);defer timer.Stop()
    select{case <-timer.C:case <-r.Context().Done():return nil,r.Context().Err()}
   }''')
a=s.index('func TestMA1243Parallel')
b=s.index('	for pair := range 4',a)
s=s[:a]+'''func TestMA1243PhysicalPacks(t *testing.T) {
 srcs:=make([][]byte,0,3)
 for _,path:=range []string{"../../lr430/inputs/nginx-1.28.0.tar.gz","../../lr442/inputs/jq-1.8.1.tar.gz","../../ma1171/inputs/sqlite-autoconf-3550000.tar.gz"}{
  b,e:=os.ReadFile(path);mustOK(t,e);srcs=append(srcs,b)
 }
 for _,lane:=range []struct{m int; delay time.Duration}{{37,0},{81,2*time.Millisecond}}{
  t.Run(fmt.Sprintf("%dMiB",lane.m),func(t *testing.T){
  local,e:=OpenStore(t.TempDir());mustOK(t,e);defer local.Close()
  records:=lane.m*8
  pack,e:=local.newPackBuilder(tierCold,nil,records);mustOK(t,e)
  buf:=make([]byte,128<<10)
  for id:=range records{
   body:=srcs[id%len(srcs)]
   off:=(id*35747)%(len(body)-len(buf))
   copy(buf,body[off:])
   binary.LittleEndian.PutUint64(buf,uint64(lane.m*65536+id))
   pack.Add(sha256.Sum256(buf),buf)
  }
  path,entries,e:=pack.Finish();mustOK(t,e)
  sealed:=filepath.Join(t.TempDir(),fmt.Sprintf("%x%s",pack.sum,packFileSuffix))
  mustOK(t,os.Rename(path,sealed));path=sealed
  _,checked,e:=loadPackFile(path);mustOK(t,e)
  if len(entries)!=records||len(checked)!=records{t.Fatal("physical pack fixture not sealed")}
  key:=fmt.Sprintf("packs/%x%s",pack.sum,packFileSuffix)
  f,e:=os.Open(path);mustOK(t,e);defer f.Close()
  stat,e:=f.Stat();mustOK(t,e)
  whole:=sha256.New();size,e:=io.Copy(whole,io.NewSectionReader(f,0,stat.Size()));mustOK(t,e)
  if size!=stat.Size(){t.Fatal("pack proof short")}
  nativeSum:=whole.Sum(nil)
'''+s[b:]
a=s.index('				var payload ma1232View')
b=s.index('				h := sha256.New()',a)
s=s[:a]+'''    var payload ma1232View
    counted:=&ma1243At{ReaderAt:f}
    payload.add(counted,size)
    readBytes:=func()int64{return counted.n.Load()}
    tracker.delay=lane.delay
'''+s[b:]
s=s.replace('"replay"', 'key')
one('if !bytes.Equal(h.Sum(nil), verify.Sum(nil)) {', 'if !bytes.Equal(h.Sum(nil), nativeSum) || !bytes.Equal(nativeSum, verify.Sum(nil)) {')
one('t.Logf("pair=%d mode=%d body=', 't.Logf("lane=%d delay=%d pair=%d mode=%d body=')
one('pair, mode, payload.size, h.Sum(nil)', 'lane.m,lane.delay.Nanoseconds(),pair, mode, payload.size, h.Sum(nil)')
assert s.endswith('\n}\n')
s=s[:-3]+'\n })\n }\n}\n'
(p/'src/ma1243_test.go').write_text(s)
