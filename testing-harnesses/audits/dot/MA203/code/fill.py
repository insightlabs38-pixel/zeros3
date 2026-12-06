from pathlib import Path
import sys
p=Path(sys.argv[1]);mode=sys.argv[2];s=p.read_text()
a=s.index('func (r *remoteStore) fill(');b=s.index('// readAt reads',a);f=s[a:b]
if mode in ('sliced','combined'):
 x='''		run := make([]*remotePage, 0, hi-lo)
		dst := make([][]byte, 0, hi-lo)
		for _, idx := range owned[lo:hi] {
			p := pages[idx-first]
			start := idx * remotePageBytes
			p.data = make([]byte, min(remotePageBytes, size-start))
			run, dst = append(run, p), append(dst, p.data)
		}'''
 y='''		// owned[lo:hi] is contiguous: its pages are a view, not a new list.
		startPage:=owned[lo]-first
		run:=pages[startPage:startPage+int64(hi-lo)]
		dst := make([][]byte, len(run))
		for i,p:=range run {
			start := p.k.idx * remotePageBytes
			p.data = make([]byte, min(remotePageBytes, size-start))
			dst[i]=p.data
		}'''
 assert x in f;f=f.replace(x,y,1)
if mode in ('inline','combined'):
 x='''		wg.Add(1)
		go func() {
			defer wg.Done()'''
 y='''		fetch:=func() {'''
 assert x in f;f=f.replace(x,y,1)
 x='''		}()
		lo = hi'''
 y='''		}
		// The final request needs no extra goroutine. Earlier disjoint
		// ranges are already in flight and still overlap this call.
		if hi==len(owned) {
			fetch()
		} else {
			wg.Go(fetch)
		}
		lo = hi'''
 assert x in f;f=f.replace(x,y,1)
p.write_text(s[:a]+f+s[b:])
