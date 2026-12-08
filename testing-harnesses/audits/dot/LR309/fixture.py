from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text().replace('TestLR307NativeRawHotSelective','TestLR309HotPackLocality').replace('LR307_REVERSE','LR309_REVERSE').replace('LR307 family=','LR309 family=')
def edit(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b)
edit('[]string{"raw", "selective-cold", "selective-raw-hot"}','[]string{"raw", "selective-raw-hot", "selective-raw-hot-large"}')
edit('''					if m != "raw" {
						tierMustSet''','''					if m != "raw" {
						target := int64(4<<20)
						if m == "selective-raw-hot-large" {target=32<<20}
						tierMustSet''')
edit('rebalanceOptions{Apply: true, TargetBytes: 4 << 20, Compress: true, keepHotRaw307: m == "selective-raw-hot"}','rebalanceOptions{Apply: true, TargetBytes: target, Compress: true, keepHotRaw307: true}')
edit('if m == "selective-raw-hot" && f.hotCompressed != 0 {','if m != "raw" && f.hotCompressed != 0 {')
edit('					full, cFull := lr306Latency(t, s, requests, false)','					lr309Receipt(t,s,requests,m,row.family)\n\t\t\t\t\tfull, cFull := lr306Latency(t, s, requests, false)')
Path(sys.argv[2]).write_text(s)
