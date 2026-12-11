from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1261/src/zeros3.go').read_text().replace('ma1261','ma1269')
for i,hook in enumerate(['hookRemoteBeforeUpload','hookRemoteAfterUpload','hookRemoteVerified']):
 probe='fireTestHook('+hook+')'
 assert s.count(probe)==1,probe
 s=s.replace(probe,'ma1269Times[%d]=time.Since(ma1269Start).Nanoseconds()\n '%i+probe,1)
(p/'src/zeros3.go').write_text(s)
t=(p.parent/'ma1261/src/ma1261_test.go').read_text().replace('ma1261','ma1269').replace('MA1261','MA1269').replace('EndToEndOffload','OffloadPhaseBreakdown')
t=t.replace('"net/http/httptest"','"net/http"\n"net/http/httptest"')
a=t.index('func TestMA1269OffloadPhaseBreakdown')
helper='''var ma1269Times [3]int64
var ma1269Start time.Time
type ma1269Delay struct{base http.RoundTripper}
func(d ma1269Delay)RoundTrip(r *http.Request)(*http.Response,error){
 tick:=time.NewTimer(3*time.Millisecond);defer tick.Stop()
 select{case <-tick.C:case <-r.Context().Done():return nil,r.Context().Err()}
 return d.base.RoundTrip(r)
}

'''
t=t[:a]+helper+t[a:]
assert t.count('{"single-wide", 1, 15 << 20}')==1
t=t.replace('{"single-wide", 1, 15 << 20}','{"single-wide",1,15<<20},{"single-wide-delayed",1,15<<20}')
t=t.replace('defer func() { s.Close(); closeRemoteStore(root) }()','''defer func() { s.Close(); closeRemoteStore(root) }()
      if lane.name=="single-wide-delayed" {
       rs,e:=remoteStoreFor(root);mustOK(t,e)
       orig:=rs.http;base:=orig.Transport;if base==nil{base=http.DefaultTransport}
       copyClient:=*orig;copyClient.Transport=ma1269Delay{base};rs.http=&copyClient
       defer func(){rs.http=orig}()
      }''')
assert 'ma1269Delay{base}' in t
t=t.replace('start := time.Now()','start := time.Now();ma1269Start=start;ma1269Times=[3]int64{}')
t=t.replace('lane.name == "single-small" || lane.name == "single-wide"','strings.HasPrefix(lane.name,"single-")')
t=t.replace('elapsed=%d",','elapsed=%d prep=%d send=%d verify=%d publish=%d",')
t=t.replace('y.TotalAlloc-x.TotalAlloc, elapsed.Nanoseconds())','y.TotalAlloc-x.TotalAlloc, elapsed.Nanoseconds(), ma1269Times[0],ma1269Times[1]-ma1269Times[0],ma1269Times[2]-ma1269Times[1],elapsed.Nanoseconds()-ma1269Times[2])')
assert 'elapsed.Nanoseconds()-ma1269Times[2]' in t
(p/'src/ma1269_test.go').write_text(t)
