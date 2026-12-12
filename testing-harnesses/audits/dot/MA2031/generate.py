from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a='type remoteLink struct {'
assert s.count(a)==1
s=s.replace(a,a+'\n ma2031Epoch time.Time\n ma2031Bytes int64\n ma2031Rate float64\n ma2031Updates int',1)
a='l.busyFrom, l.busyBytes = time.Now(), 0'
assert s.count(a)==1
s=s.replace(a,a+'\n l.ma2031Epoch,l.ma2031Bytes=l.busyFrom,0\n if l.ma2031Rate==0{l.ma2031Rate=l.bw}',1)
a='l.busyBytes += n'
assert s.count(a)==1
s=s.replace(a,a+'''
 l.ma2031Bytes+=n
 if elapsed:=time.Since(l.ma2031Epoch).Seconds();elapsed>=max(.20,2*l.rtt)&&l.ma2031Bytes>=64<<10&&l.inflight>1{
  l.ma2031Rate=ewma(l.ma2031Rate,float64(l.ma2031Bytes)/elapsed)
  l.ma2031Epoch=time.Now()
  l.ma2031Bytes=0
  l.ma2031Updates++
 }
''',1)
p.write_text(s)
z=Path('lr649/src/lr649_test.go').read_text()
n=z[z.index('type lr649Shaper'):z.index('func TestLR649ReleaseHistoryRestores')]
Path('ma2031/ma2031_shaper_test.go').write_text('package main\nimport ("io";"net/http";"sync";"sync/atomic";"time")\n'+n.replace('lr649','ma2031'))
