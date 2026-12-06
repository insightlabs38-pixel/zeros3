#!/usr/bin/env python3
"""Research-only recent-request control, built on the LR85 window ablation."""
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
test=Path(sys.argv[2]).read_text()
old='var stageLR85Mode string'
assert s.count(old)==1
s=s.replace(old,old+'''
var stageLR85ForegroundAt atomic.Int64
var stageLR85Epoch = time.Now()

func stageLR85Mark() {
	now := time.Since(stageLR85Epoch).Nanoseconds()
	for old:=stageLR85ForegroundAt.Load();old<now;old=stageLR85ForegroundAt.Load(){
		if stageLR85ForegroundAt.CompareAndSwap(old,now){ return }
	}
}
func stageLR85Recent() bool {
	at := stageLR85ForegroundAt.Load()
	return at > 0 && time.Since(stageLR85Epoch).Nanoseconds()-at < int64(8*time.Millisecond)
}
''')
a='stageLR85Mode == "pressure16" && s.fg.n.Load() > 0)'
assert s.count(a)==1
s=s.replace(a,'stageLR85Mode == "pressure16" && s.fg.n.Load() > 0 ||\n stageLR85Mode=="hold16" && (s.fg.n.Load() > 0 || stageLR85Recent()))')
r='recordLimit := stageWindowRecords'
assert s.count(r)==1
s=s.replace(r,r+'\n if pause!=nil && stageLR85Mode=="fixed32" {recordLimit=32}')
a='httpSrv := httptest.NewServer(srv)'
assert test.count(a)==1
test=test.replace(a,'''httpSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
		stageLR85Mark()
		srv.ServeHTTP(w,r)
	}))''')
a='x.err = store.stageRecordsParallel(b, batch, read, func(_ compactCandidate, e error) error { return e }, comp, 2, pause)'
assert test.count(a)==1
test=test.replace(a,'''workers:=2
		if mode=="worker1" {workers=1}
		x.err = store.stageRecordsParallel(b, batch, read, func(_ compactCandidate, e error) error { return e }, comp, workers, pause)''')
a='start := time.Now()'
assert test.count(a)==1
test=test.replace(a,'stageLR85ForegroundAt.Store(0)\n start := time.Now()')
Path(sys.argv[3]).write_text(s)
Path(sys.argv[4]).write_text(test)
