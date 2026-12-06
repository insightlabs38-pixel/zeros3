from pathlib import Path
p=Path("stress/zeros3.go")
s=p.read_text()
mark="func (w *nsTableWriter) add("
assert s.count(mark)==1
s=s.replace(mark,"var ma212Min = 0 // lab-only ablation\n\n"+mark)
a=s.index(mark)
b=s.index("func (w *nsTableWriter) flush",a)
x=s[a:b]
assert x.count("len(w.page) >= 0")==1
x=x.replace("len(w.page) >= 0","len(w.page) >= ma212Min")
x=x.replace("w.prior != nil","ma212Min >= 0 && w.prior != nil")
s=s[:a]+x+s[b:]
p.write_text(s)
p=Path("stress/lr137_test.go")
s=p.read_text().replace('func TestLR139ExactPages','func TestMA212Stress')
mark='root := os.Getenv("LR137_STORE")'
assert s.count(mark)==1
s=s.replace(mark,'''if x,e:=strconv.Atoi(os.Getenv("MA212_MIN"));e==nil{ma212Min=x}
	'''+mark,1)
mark="for stage := range 4 {"
assert s.count(mark)==1
s=s.replace(mark,'''stages,e:=strconv.Atoi(os.Getenv("MA212_STAGES"))
	if e!=nil||stages<1||stages>64{t.Fatal("set stages 1-64")}
	for stage := range stages {''')
mark='case "boundary-churn":'
assert s.count(mark)==1
s=s.replace(mark,'''case "sparse-churn":
			for i:=range 103 {
				k:=stage*128+i
				key:=lr136Key(k)
				if e=s.DeleteObject("bench",key);e!=nil{t.Fatal(e)}
				absent[key]=true
				delete(oracle,key)
			}
			for i:=range 103 {
				k:=n+stage*128+i
				put(lr136Key(k),k,stage*103+i+1)
			}
		'''+mark)
mark="old = next"
assert s.count(mark)==1
s=s.replace(mark,'''sizes:=append([]uint32(nil),s.ns.gen.meta.Obj.Len...)
		slices.Sort(sizes)
		fmt.Printf("MA212D stage=%d min=%d pages=%d first=%d p10=%d median=%d max=%d file=%d\\n",stage,ma212Min,len(sizes),sizes[0],sizes[len(sizes)/10],sizes[len(sizes)/2],sizes[len(sizes)-1],next.v4)
		'''+mark)
s=s.replace('"strconv"','"strconv"\n"slices"')
p.write_text(s)
