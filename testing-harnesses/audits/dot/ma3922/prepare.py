from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace('MA3914','MA3922')
p="""package main
import ("bytes";"context";"encoding/binary";"fmt";"testing";"sync";"sync/atomic")
var ma3858Mode int
var ma3922ReadObserve func([32]byte,int64,int64)
"""
x='for offset,shape:=range [][]int{{0,1},{0,2},{0,2,4}}{'
assert s.count(x)==1
s=s.replace(x,'''var capture atomic.Bool
 type call struct{ id [32]byte; off,n int64 }
 var mu sync.Mutex
 var calls []call
 ma3922ReadObserve=func(id [32]byte,off,n int64) {
   if !capture.Load(){return}
   mu.Lock();calls=append(calls,call{id,off,n});mu.Unlock()
 }
 defer func(){capture.Store(false)}()
 for _,frames:=range []int{1,4} {
 '''+x)
s=s.replace('t.Run(fmt.Sprint(shape),','t.Run(fmt.Sprintf("frames%d-%v",frames,shape),')
i=s.index('    var prog,target []byte');j=s.index('    key:=',i)
s=s[:i]+'''    var target []byte
    var progs [][]byte
    var spans []int64
    each:=64
    if frames==4 {each=31}
    for frame:=range frames {
      var prog []byte
      for i:=range each {
        j:=(i+frame)%len(shape)
        at:=2048+(i%4)*128+frame*113
        prog=append(prog,1)
        prog=binary.AppendUvarint(prog,uint64(j))
        prog=binary.AppendUvarint(prog,uint64(at))
        prog=binary.AppendUvarint(prog,128)
        target=append(target,ws[shape[j]].data[at:at+128]...)
      }
      flag:=byte(47+offset+frame)
      prog=append(prog,0,1,flag)
      target=append(target,flag)
      spans=append(spans,int64(each*128+1))
      progs=append(progs,prog)
    }
'''+s[j:]
s=s.replace('fmt.Sprintf("descendant-%d",offset)','fmt.Sprintf("descendant-%d-%d",frames,offset)').replace('refs,[]int64{int64(len(target))},[][]byte{prog}','refs,spans,progs')
s=s.replace('t.Logf("MA3922 price shape=%d mode=', 't.Logf("MA3922 price frames=%d shape=%d mode=').replace('held-total=%d",offset,mode,','held-total=%d",frames,offset,mode,')
x='if out:=signed(key,0,len(target)-1);!bytes.Equal(out,target[:len(target)-1]){t.Fatal("signed clipped native bytes")}'
assert s.count(x)==1
s=s.replace(x,'''mu.Lock();calls=calls[:0];mu.Unlock()
      capture.Store(true)
      '''+x+'''
      capture.Store(false)
      mu.Lock()
      distinct:=map[call]bool{}; var vol int64
      for _,c:=range calls{distinct[c]=true;vol+=c.n}
      t.Logf("MA3922 signed geometry frames=%d scope=%d arm=%d calls=%d distinct=%d total-logical=%d",frames,offset,mode,len(calls),len(distinct),vol)
      mu.Unlock()''')
s=s.rstrip()+'\n}\n'
b.write_text(p+s)
