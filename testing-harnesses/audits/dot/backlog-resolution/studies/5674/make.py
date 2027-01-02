from pathlib import Path
import subprocess,tempfile
src=Path('owner267/zeros3.go').read_text()
def edit(a,b):
 global src
 assert src.count(a)==1,(a[:150],src.count(a));src=src.replace(a,b)
edit('type TemporalRule struct {\n','type TemporalRule struct {\n\tIntervals string `json:"intervals,omitempty"` // binary edge property with canonical half-open interval pairs\n\tIntervalTime string `json:"interval_time,omitempty"` // integer or timestamp (Unix microseconds)\n')
edit('type tgrDef struct {\n','type tgrDef struct {\n\tInterval uint32 `json:"interval,omitempty"` // stable edge property ID\n')
edit('''\tif d.Edge == [2]uint32{} {
		return nil, gphErr("edges have neither %q nor %q", cmp.Or(r.From, "valid_from"), cmp.Or(r.To, "valid_to"))
	}''','''\tif r.Intervals!="" {
		id,ok:=g.def.property(gphEdges)(r.Intervals)
		j,found:=g.def.side[gphEdges].byID(id)
		if !ok||!found||g.def.side[gphEdges].Fields[j].Type.Kind!=TypedBinary {return nil,gphErr("edges have no binary interval property %q",r.Intervals)}
		if r.IntervalTime!="integer"&&r.IntervalTime!="timestamp" {return nil,gphErr("interval_time is integer or timestamp")}
		if d.Time!=""&&d.Time!=r.IntervalTime {return nil,gphErr("interval list time differs from scalar validity bounds")}
		d.Time,d.Interval=r.IntervalTime,id
	} else if r.IntervalTime!="" {return nil,gphErr("interval_time requires intervals")}
	if d.Edge == [2]uint32{} && d.Interval==0 {
		return nil, gphErr("edges have neither %q nor %q", cmp.Or(r.From, "valid_from"), cmp.Or(r.To, "valid_to"))
	}''')
edit('''\tat     [2][2]int   // their places among the fields read; -1: none''','''\tat     [2][2]int   // their places among the fields read; -1: none
	intervalAt int // selected binary edge list, or -1''')
edit('x := &tgrGraph{g: g, d: d, many: map[uint64][]tgrSpan{}}','x := &tgrGraph{g: g, d: d, many: map[uint64][]tgrSpan{},intervalAt:-1}')
edit('''\tfor _, t := range append([]uint32{d.Periods}, d.Types...) {''','''\tif d.Interval!=0 {
		j,ok:=g.def.side[gphEdges].byID(d.Interval)
		if !ok||g.def.side[gphEdges].Fields[j].Type.Kind!=TypedBinary{return nil,gphErr("generation %d has no binary interval property %d",g.rd.root.Gen,d.Interval)}
		x.intervalAt=len(x.fields[gphEdges])
		x.fields[gphEdges]=append(x.fields[gphEdges],g.def.side[gphEdges].Fields[j].Name)
	}
	for _, t := range append([]uint32{d.Periods}, d.Types...) {''')
edit('''func (x *tgrGraph) own(at [2]int, vals []TypedValue) tgrSpan {''',Path('studies/5674/extension.go.txt').read_text()+'\nfunc (x *tgrGraph) own(at [2]int, vals []TypedValue) tgrSpan {')
edit('''\t\t\tif e.Type == x.d.Periods && e.From == e.To {
				x.many[e.From] = append(x.many[e.From], x.own(x.at[gphEdges], e.Values))
			}''','''\t\t\tif e.Type == x.d.Periods && e.From == e.To {
				if x.d.Interval==0 {x.many[e.From] = append(x.many[e.From], x.own(x.at[gphEdges], e.Values))} else {
					o,err:=x.edgeOwn(x.at[gphEdges],x.intervalAt,e.Values);if err!=nil{return err}
					x.many[e.From]=append(x.many[e.From],o.spans()...)
				}
			}''')
edit('''\t\t\tif e.From == e.To {
				l, periods = append(l, x.own(x.at[gphEdges], e.Values)), true
			}''','''\t\t\tif e.From == e.To {
				periods=true
				if x.d.Interval==0 {l=append(l,x.own(x.at[gphEdges],e.Values))} else {
					o,err:=x.edgeOwn(x.at[gphEdges],x.intervalAt,e.Values);if err!=nil{return err};l=append(l,o.spans()...)
				}
			}''')
edit('''\tx.room[0] = append(x.room[0][:0], s)
	if !x.d.Clip {''','''\treturn x.effectiveSpans(from,to,[]tgrSpan{s})
}

func (x *tgrGraph) effectiveSpans(from,to uint64,spans []tgrSpan)([]tgrSpan,error){
	if len(spans)==0{return nil,nil}
	x.room[0] = append(x.room[0][:0], spans...)
	if !x.d.Clip {''')
a='x.effective(e.From, e.To, x.own(x.at[gphEdges], e.Values))'
# existing three call sites plus new helper uses differently formatted expression
assert src.count(a)==3
src=src.replace(a,'x.edgeEffective(e)')
edit('''\tat := [2][2][2]int{{places(a, 0), places(a, 1)}, {places(b, 0), places(b, 1)}}
	moved := map[uint64]bool{}
	put := func(x *tgrGraph, l gphLink, own tgrSpan) error {''','''\tat := [2][2][2]int{{places(a, 0), places(a, 1)}, {places(b, 0), places(b, 1)}}
	manyAt:=[2]int{-1,-1}
	for i,x:=range []*tgrGraph{a,b}{if x.intervalAt>=0 {
		f:=slices.DeleteFunc(slices.Clone(fields),func(n string)bool{_,ok:=x.g.def.property(gphEdges)(n);return !ok})
		manyAt[i]=slices.Index(f,x.fields[gphEdges][x.intervalAt])
	}}
	moved := map[uint64]bool{}
	put := func(x *tgrGraph, l gphLink, own tgrOwned) error {''')
edit('s, err := x.effective(l.from, l.to, own)','s, err := x.effectiveOwned(l.from, l.to, own)')
edit('''\t\town tgrSpan
	}
	var later []change''','''\t\town tgrOwned
	}
	var later []change''')
edit('''\t\t\t\tlater = append(later, change{x, gphLink{e.From, e.To, e.ID, e.Type}, x.own(at[i][1], e.Values)})''','''\t\t\t\to,err:=x.edgeOwn(at[i][1],manyAt[i],e.Values)
				if err!=nil{return err}
				later = append(later, change{x, gphLink{e.From, e.To, e.ID, e.Type}, o})''')
edit('''\t\t\t\treturn put(x, gphLink{e.From, e.To, e.ID, e.Type}, x.own(x.at[gphEdges], e.Values))''','''\t\t\t\to,err:=x.edgeOwn(x.at[gphEdges],x.intervalAt,e.Values)
				if err!=nil{return err}
				return put(x, gphLink{e.From, e.To, e.ID, e.Type}, o)''')
edit('''\t\t\t\tl = tgrJoin([]tgrSpan{x.own(x.at[side], e.Values)})''','''\t\t\t\to,err:=x.edgeOwn(x.at[side],x.intervalAt,e.Values)
				if err!=nil{return err};l=o.spans()''')
edit('if q.From+q.To+q.Ends+q.Periods != "" || q.Types != nil {','if q.From+q.To+q.Ends+q.Periods+q.Intervals+q.IntervalTime != "" || q.Types != nil {')
# The revision-event model explicitly accepts one pair only; don't silently interpret lists.
edit('''\trule := rules.TemporalRule
	rule.Ends, rule.Types = "", nil''','''\trule := rules.TemporalRule
	if rule.Intervals!=""||rule.IntervalTime!=""{return nil,gphErr("revision events take one validity pair; edit interval-list properties through graph operations")}
	rule.Ends, rule.Types = "", nil''')
# Rule checks use every interval and check other edges' own sets.
edit('''\t\t\t\tif s := x.own(x.at[gphEdges], e.Values); max(s.from, own.from) < min(s.to, own.to) {
					b.other, b.why = e.ID, fmt.Sprintf("edge %d between the same vertices is valid at the same time", e.ID)
					return errGraphStop
				}''','''\t\t\t\to,err:=x.edgeOwn(x.at[gphEdges],x.intervalAt,e.Values)
				if err!=nil{return err}
				for _,s:=range o.spans(){if max(s.from,own.from)<min(s.to,own.to){
					b.other, b.why = e.ID, fmt.Sprintf("edge %d between the same vertices is valid at the same time", e.ID)
					return errGraphStop
				}}''')
edit('''\t\town := x.own(x.at[gphEdges], e.Values)
		out.Never += int64(b2i(own.from >= own.to))
		out.Reversed += int64(b2i(own.from > own.to))
		b, err := x.breaks(gphLink{e.From, e.To, e.ID, e.Type}, own, rules)
		if err == nil && b.why != "" {
			if out.Broken++; len(out.Some) < 20 {
				out.Some = append(out.Some, TemporalBrokenRow{e.ID, e.Key, b.why})
			}
		}
		return err''','''\t\to,err:=x.edgeOwn(x.at[gphEdges],x.intervalAt,e.Values)
		if err!=nil{return err}
		spans:=o.spans()
		out.Never += int64(b2i(len(spans)==0))
		out.Reversed += int64(b2i(o.single.from>o.single.to))
		for _,own:=range spans {
			b,err:=x.breaks(gphLink{e.From,e.To,e.ID,e.Type},own,rules)
			if err!=nil{return err}
			if b.why!=""{if out.Broken++;len(out.Some)<20{out.Some=append(out.Some,TemporalBrokenRow{e.ID,e.Key,b.why})};break}
		}
		return nil''')
with tempfile.TemporaryDirectory(dir='/tmp') as d:
 p=Path(d)/'zeros3.go';p.write_text(src)
 subprocess.run(['/tmp/zs-go1275/go/bin/gofmt','-w',str(p)],check=True)
 a=subprocess.run(['diff','-u','--label','a/zeros3.go','--label','b/zeros3.go','owner267/zeros3.go',str(p)],stdout=subprocess.PIPE);assert a.returncode==1
 Path('studies/5674/candidate.patch').write_bytes(a.stdout)
 subprocess.run(['git','hash-object',str(p)],check=True);subprocess.run(['sha256sum',str(p)],check=True)
