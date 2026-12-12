from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a='type remotePage struct {'
assert s.count(a)==1
s=s.replace(a,a+'\n ma2022Shadow atomic.Pointer[ma2022Answer]',1)
i=s.index('func (r *remoteStore) readAtCtx(')
a='\tfor _, pg := range pages {\n\t\t<-pg.ready'
k=s.index(a,i)
s=s[:k]+s[k:].replace(a,'''	for _, pg := range pages {
        if delay:=ma2022Delay.Load();delay>0 && len(owned)==0 && first==last && len(p)<=4096 {
            if data,ok,err:=r.ma2022Wait(ctx,pg,key,size,time.Duration(delay));err!=nil {
                return err
            } else if ok {
                copy(p,data[off-first*remotePageBytes:])
                return nil
            }
        }
		<-pg.ready''',1)
extra="""
var ma2022Delay atomic.Int64
type ma2022Answer struct {ready chan struct{}; data []byte; err error}

// Test-only second answer. It never populates or changes the shared cache page.
func (r *remoteStore) ma2022Wait(ctx context.Context,pg *remotePage,key string,size int64,delay time.Duration)([]byte,bool,error){
 select {case <-pg.ready:return nil,false,nil;default:}
 timer:=time.NewTimer(delay);defer timer.Stop()
 select{
 case <-pg.ready:return nil,false,nil
 case <-ctx.Done():return nil,false,ctx.Err()
 case <-timer.C:
 }
 select{case <-pg.ready:return nil,false,nil;default:}
 a:=pg.ma2022Shadow.Load()
 if a==nil{
    trial:=&ma2022Answer{ready:make(chan struct{})}
    if pg.ma2022Shadow.CompareAndSwap(nil,trial){
        a=trial
        go func(){
            defer close(trial.ready)
            start:=pg.k.idx*remotePageBytes
            ans:=make([]byte,min(remotePageBytes,size-start))
            trial.err=r.readAtCtx(ctx,key,size,ans,start,false)
            if trial.err==nil{trial.data=ans}
        }()
    }else{a=pg.ma2022Shadow.Load()}
 }
 select{
 case <-pg.ready:return nil,false,nil
 case <-ctx.Done():return nil,false,ctx.Err()
 case <-a.ready:return a.data,a.err==nil,nil
 }
}

"""
p.write_text(s[:i]+extra+s[i:])
