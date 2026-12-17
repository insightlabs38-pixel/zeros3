from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:3])
mode=sys.argv[3]
s=a.read_text().replace('TestMA4552SignedOffloadIndex','TestMA4558SignedPlan').replace('MA4552','MA4558')
if mode!='clean':
 s=s.replace('"bytes"','"bytes"\n "crypto/sha256"\n "sync"',1)
 old='var logical int64'
 assert s.count(old)==1
 s=s.replace(old,'''var mu sync.Mutex
			var full,part,ranges int
			seq:=sha256.New()
			ma4558Span = func(partial bool){
				mu.Lock();defer mu.Unlock()
				if partial{part++}else{full++}
			}
			ma4558Range = func(off,end int64){
				mu.Lock();defer mu.Unlock()
				ranges++
				fmt.Fprintln(seq,off,end)
			}
			var logical int64''')
 old='x := cl.snapshot()'
 s=s.replace(old,old+'''
			if arm==1 && (part==0 || ranges==0 || (full > 0) != WAS_STOCK){t.Fatal("plan shape",arm,full,part,ranges)}
			t.Logf("MA4558 plan arm=%d complete=%d partial=%d ranges=%d hash=%x",arm,full,part,ranges,seq.Sum(nil))
'''.replace('WAS_STOCK',str(mode=='stock').lower()))
b.write_text(s)
