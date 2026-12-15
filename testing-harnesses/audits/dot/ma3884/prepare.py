from pathlib import Path
import sys
a,b,c=map(Path,sys.argv[1:])
s=a.read_text().replace('ma3860','ma3884').replace('MA3860','MA3884').replace('"bytes"','"bytes"\n "context"')
s=s.replace('base  http.RoundTripper','base  http.RoundTripper\n pacer *ma3884Pacer')
x='res.Body = &ma3884Body{ReadCloser: res.Body, release: release}'
assert s.count(x)==1
s=s.replace(x,'''if t.pacer!=nil && res.ContentLength>=0 {
      res.Body=&ma3884Paced{ReadCloser:res.Body,gate:t.pacer,ctx:r.Context(),left:res.ContentLength}
    }
    '''+x)
x='for _, parallel := range []int{1, 4} {'
assert s.count(x)==1
s=s.replace(x,'''for _,period:=range []time.Duration{0,time.Millisecond,3*time.Millisecond} {
     for _, parallel := range []int{1,4} {''')
s=s.replace('rounds := 7','rounds := 5')
s=s.replace('fmt.Sprintf("slots%d-correct%t-round%d-arm%d", parallel, correct, j, mode)', 'fmt.Sprintf("pace%d-slots%d-correct%t-round%d-arm%d",period,parallel,correct,j,mode)')
x='throttle := &ma3884Transport{base: base, slots: make(chan struct{}, parallel), delay: 10 * time.Millisecond}'
assert s.count(x)==1
s=s.replace(x,'''pacer:=ma3884Start(period)
                        if pacer!=nil {defer close(pacer.done)}
                        throttle := &ma3884Transport{pacer:pacer,base: base, slots: make(chan struct{}, parallel), delay: 10*time.Millisecond}''')
x='t.Logf("MA3884 price slots=%d correct=%t round=%d arm=%d ns=%d bytes=%d gets=%d", parallel, correct, j, mode, ns, bytes, gets)'
assert s.count(x)==1
s=s.replace(x,'t.Logf("MA3884 price pace=%d slots=%d correct=%t round=%d arm=%d ns=%d bytes=%d gets=%d",period,parallel,correct,j,mode,ns,bytes,gets)')
s=s.replace('t.Log("MA3884 exact:', '}\n t.Log("MA3884 exact:')
b.write_text(s+'\n'+c.read_text())
