// Test-only deadline and hint pressure controls. No callback is configured
// by the production engine; the generator is an audit experiment.
const hintCapMA4784 = 2*time.Second

func hintedDelayMA4784(resp *http.Response, now time.Time)(time.Duration,bool,bool){
 if resp==nil||(resp.StatusCode!=429&&resp.StatusCode!=503){return 0,false,true}
 values:=resp.Header.Values("Retry-After")
 if len(values)!=1{return 0,false,true}
 value:=strings.TrimSpace(values[0])
 if value==""{return 0,false,true}
 digits:=true
 for _,c:=range value{if c<'0'||c>'9'{digits=false;break}}
 if digits{
   n,e:=strconv.ParseUint(value,10,64)
   if e!=nil||n>uint64(hintCapMA4784/time.Second){return 0,true,false}
   return time.Duration(n)*time.Second,n>0,true
 }
 date,e:=http.ParseTime(value)
 if e!=nil||!date.After(now){return 0,false,true}
 d:=date.Sub(now)
 if d>hintCapMA4784{return 0,true,false}
 return d,true,true
}

func retryWaitMA4784(ctx context.Context,resp *http.Response,attempt int)(func()bool,bool){
 now:=time.Now()
 floor,used,allowed:=hintedDelayMA4784(resp,now)
 if !allowed{return nil,false}
 if !used{return func()bool{return peerBackoff(ctx,attempt)},true}
 span:=time.Duration(int64(peerRetryDelay)<<(attempt-1))
 if d,has:=ctx.Deadline();has{
   slack:=d.Sub(now)-floor
   if slack<=0{return nil,false}
   span=min(span,slack)
 }
 span=min(span,hintCapMA4784-floor)
 if span>1{floor+=time.Duration(rand.Int64N(int64(span)))}
 return func()bool{
   t:=time.NewTimer(floor);defer t.Stop()
   select{case <-ctx.Done():return false;case <-t.C:return true}
 },true
}
