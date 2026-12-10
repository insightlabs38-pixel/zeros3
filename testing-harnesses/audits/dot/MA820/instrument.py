from pathlib import Path
p=Path(__file__).parent/'source'/'zeros3.go';s=p.read_text()
a=s.index('func (p *repGTPack) Resolve(');b=s.index('// Object materialises',a);z=s[a:b]
old='''		kids := append([]int(nil), ofsKids[i]...)
		if w, ok := refWait[string(e.ID)]; ok {
			kids = append(kids, w...)
			delete(refWait, string(e.ID))
		}'''
new='''		var kids []int
		if ma820Mode&1!=0{
			kids=ofsKids[i] // collection finished; read-only in the frame
			if w,ok:=refWait[string(e.ID)];ok{
				if len(kids)==0{kids=w}else{
					add:=make([]int,0,len(kids)+len(w))
					add=append(add,kids...)
					kids=append(add,w...)
				}
				delete(refWait,string(e.ID))
			}
		}else{
			kids=append([]int(nil),ofsKids[i]...)
			if w,ok:=refWait[string(e.ID)];ok{
				kids=append(kids,w...)
				delete(refWait,string(e.ID))
			}
		}'''
assert z.count(old)==1;z=z.replace(old,new)
old='''			if f.next >= len(f.kids) {
				stack = stack[:len(stack)-1]'''
new='''			if f.next >= len(f.kids) {
				if ma820Mode&2!=0{*f=frame{}}
				stack = stack[:len(stack)-1]'''
assert z.count(old)==1;z=z.replace(old,new)
z=z.replace('stack = stack[:len(stack)-1]','''stack = stack[:len(stack)-1]
                if ma820Observe{
                    var bytes int
                    for _,old:=range stack[len(stack):cap(stack)]{bytes+=len(old.payload)}
                    ma820Stale=max(ma820Stale,bytes)
                }''')
p.unlink();p.write_text(s[:a]+'var ma820Mode,ma820Stale int\nvar ma820Observe bool\n\n'+z+s[b:])
