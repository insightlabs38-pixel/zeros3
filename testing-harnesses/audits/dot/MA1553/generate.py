from pathlib import Path
p=Path(__file__).resolve().parent/'src'/'zeros3.go'
s=p.read_text()
a=s.index('func (p *remotePlan) flush()')
q='''var ma1553Merge bool
var ma1553Original, ma1553Physical int

type ma1553Key struct {
	root, key, digest string
	size int64
}
'''
s=s[:a]+q+s[a:]
x='func (p *remotePlan) flush() {'
assert s.count(x)==1
s=s.replace(x,x+'''
	ma1553Original += len(p.ranges)
	if ma1553Merge && len(p.ranges) > 1 {
		type job struct {
			body *remoteBody
			rs [][2]int64
		}
		grouped := make(map[ma1553Key]job)
		same := false
		for b, ranges := range p.ranges {
			k := ma1553Key{b.root,b.side.Key,b.side.ObjectSHA256,b.side.ObjectSize}
			prev, ok := grouped[k]
			if ok {
				same = true
				prev.rs = append(prev.rs, ranges...)
				grouped[k] = prev
			} else {
				grouped[k] = job{b,ranges}
			}
		}
		if same {
			ma1553Physical += len(grouped)
			for _, item := range grouped {
				b := item.body
				if st, err := remoteStoreFor(b.root); err == nil {
					st.noteObject(b.side)
					st.prefetch(b.side.Key, b.side.ObjectSize, item.rs)
				}
			}
			clear(p.ranges)
			return
		}
	}
	ma1553Physical += len(p.ranges)''')
p.write_text(s)
