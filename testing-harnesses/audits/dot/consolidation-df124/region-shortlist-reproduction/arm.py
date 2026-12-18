from pathlib import Path
import sys
p=Path(sys.argv[1])
mode=sys.argv[2]
assert mode in ("exactcap", "heap")
s=p.read_text()
a=s.index('\ttype sc struct {',s.index('func (x *rsIndex) rank('))
b=s.index('\tshort := top(rare',a)
stock=s[a:b]
assert stock.count('\t\tvar out []int32')==1
t=stock.replace('\t\tvar out []int32','\t\tvar out []int32\n\t\tif n := min(len(all), k); n > 0 {\n\t\t\tout = make([]int32, 0, n)\n\t\t}')
if mode=="heap":
    t=t.replace('\t\tvar all []sc','''		var all []sc
		compare := func(a,b sc) int { return cmp.Or(cmp.Compare(b.s,a.s),cmp.Compare(a.u,b.u)) }
		if k > 0 && k <= 64 && len(m) > max(128, 8*k) {
			var scratch [64]sc
			h := scratch[:0]
			for u, score := range m {
				if !ok(u) { continue }
				v := sc{u,score}
				if len(h) < k {
					i := len(h)
					h = append(h,v)
					for i > 0 {
						p := (i-1)/2
						if compare(h[p],h[i]) >= 0 { break }
						h[p],h[i] = h[i],h[p]
						i=p
					}
					continue
				}
				if compare(v,h[0]) >= 0 { continue }
				h[0]=v
				for i:=0; 2*i+1 < len(h); {
					c:=2*i+1
					if c+1 < len(h) && compare(h[c],h[c+1]) < 0 { c++ }
					if compare(h[i],h[c]) >= 0 { break }
					h[i],h[c]=h[c],h[i]
					i=c
				}
			}
			slices.SortFunc(h,compare)
			if len(h)==0 { return nil }
			out:=make([]int32,len(h))
			for i,v:=range h {out[i]=v.u}
			return out
		}''')
p.write_text(s[:a]+t+s[b:])
