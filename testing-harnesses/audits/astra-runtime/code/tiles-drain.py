"""Retain BWI engine and counters. Join every HTTP handler before
checking that the engine has no work outstanding. Diagnostic only."""
from pathlib import Path
import sys
p=Path(sys.argv[1])/'zeros3_astra_lab_test.go'
s=p.read_text()
def sub(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
sub('"net/http/httptest"','"net/http"\n"net/http/httptest"')
sub('ts := httptest.NewServer(srv)', '''var active sync.WaitGroup
ts:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request){
 active.Add(1)
 defer active.Done()
 srv.ServeHTTP(w,r)
}))''')
sub('bg.Wait()',r'''bg.Wait()
preHeld,preBusy:=authLongHeld.Load(),authLongBusy.Load()
began:=time.Now()
active.Wait()
fmt.Printf("join=%s priorHeld=%d priorBusy=%d waitNS=%d held=%d busy=%d\n",spec,preHeld,preBusy,time.Since(began).Nanoseconds(),authLongHeld.Load(),authLongBusy.Load())''')
p.write_text(s)
