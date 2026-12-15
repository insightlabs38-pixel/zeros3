type ma3884Pacer struct {
 ticks chan struct{}
 done chan struct{}
}
func ma3884Start(period time.Duration)*ma3884Pacer {
 if period==0 {return nil}
 p:=&ma3884Pacer{ticks:make(chan struct{},1),done:make(chan struct{})}
 go func(){
  tick:=time.NewTicker(period);defer tick.Stop()
  for{select {
   case <-p.done:return
   case <-tick.C:
      select {case p.ticks<-struct{}{}:default:}
  }}
 }()
 return p
}
type ma3884Paced struct {
 io.ReadCloser
 gate *ma3884Pacer
 ctx context.Context
 left int64
}
func (b *ma3884Paced) Read(dst []byte)(int,error) {
 if b.left<=0 || len(dst)==0 {return b.ReadCloser.Read(dst)}
 select {case <-b.gate.ticks:case <-b.ctx.Done(): return 0,b.ctx.Err()}
 n,e:=b.ReadCloser.Read(dst[:min(4096,len(dst))])
 b.left-=int64(n)
 return n,e
}
