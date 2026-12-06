from pathlib import Path
import sys
src,dst,*fl=sys.argv[1:]
s=Path(src).read_text()
a=s.index('func repDXnewOffCoderAt('); b=s.index('\n// Port source:',a)
x=s[a:b]
def r(a,b):
 global x
 assert x.count(a)==1,(a[:60],x.count(a))
 x=x.replace(a,b)
if 'reserve' in fl or 'runs' in fl:
 r('byType := map[uint16]*tab{}','''type inv struct { first, last, count int; split bool }
	index := make(map[uint16]inv, repDXnumOffKinds)
	for i := 0; i < len(w.Items); {
		t := w.Items[i].Type
		j := i + 1
		for j < len(w.Items) && w.Items[j].Type == t { j++ }
		v := index[t]
		if v.count == 0 { v.first = i } else { v.split = true }
		v.last = j
		v.count += j-i
		index[t] = v
		i = j
	}
	byType := map[uint16]*tab{}''')
 r('var end []int64\n\t\t\tfor _, it := range w.Items {','''var end []int64
			v := index[t]
			count := v.count
			if t == repDXTypeStringData { count += len(w.StrOff) }
			if count > 0 {
				tb.list = make([]int64,0,count)
				end = make([]int64,0,count)
			}
			items := w.Items
			/*ranges*/
			for _, it := range items {''')
 if 'runs' in fl:
  r('/*ranges*/','if !v.split { items = items[v.first:v.last] }')
 else:r('/*ranges*/','')
if 'sort' in fl:
 r('sort.SliceIsSorted(tb.list, func(i, j int) bool { return tb.list[i] < tb.list[j] })','slices.IsSorted(tb.list)')
Path(dst).write_text(s[:a]+x+s[b:])
