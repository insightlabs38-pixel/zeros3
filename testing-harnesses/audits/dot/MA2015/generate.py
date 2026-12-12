from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a='type remotePage struct {'
assert s.count(a)==1
s=s.replace(a,a+'\n\tma2015Hedged atomic.Bool',1)
i=s.index('func (r *remoteStore) readAtCtx(')
a='	for _, pg := range pages {\n\t\t<-pg.ready'
k=s.index(a,i)
s=s[:k]+s[k:].replace(a,'''	for _, pg := range pages {
		if d:=ma2015Delay.Load();d>0 && len(owned)==0 && first==last && len(p)<=4096 {
		 select{
		 case <-pg.ready:
		 default:
		  timer:=time.NewTimer(time.Duration(d))
		  select{
		  case <-pg.ready:
		   timer.Stop()
		  case <-ctx.Done():
		   timer.Stop()
		   return ctx.Err()
		  case <-timer.C:
		   // Narrow diagnostic: one exact bypass per shared page. Don't
		   // publish a second answer into an existing in-flight page.
		   select{
		   case <-pg.ready:
		   default:
		    if pg.ma2015Hedged.CompareAndSwap(false,true){
		     return r.readAtCtx(ctx,key,size,p,off,false)
		    }
		   }
		  }
		 }
		}
		<-pg.ready''',1)
s=s[:i]+'var ma2015Delay atomic.Int64\n\n'+s[i:]
p.write_text(s)
