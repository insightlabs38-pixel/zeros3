from pathlib import Path
p=Path("ma735/source/zeros3.go")
s=p.read_text()
a=s.index("type nsPageShard struct")
b=s.index("// ---- generation file: writer ----",a)
part=s[a:b]
part=part.replace("type nsPageShard struct {","type nsPageShard struct {\n ma735Lookups, ma735Hits, ma735Front uint64")
old="""	if el, ok := sh.m[k]; ok {
		sh.lru.MoveToFront(el)"""
new="""	sh.ma735Lookups++
	if el, ok := sh.m[k]; ok {
		sh.ma735Hits++
		if sh.lru.Front() == el {
			sh.ma735Front++
		}
		sh.lru.MoveToFront(el)"""
assert part.count(old)==1
p.write_text(s[:a]+part.replace(old,new)+s[b:])
