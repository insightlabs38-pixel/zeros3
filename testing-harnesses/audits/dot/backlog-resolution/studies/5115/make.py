from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def sub(a,b):
 global s
 assert s.count(a)==1,(a[:120],s.count(a));s=s.replace(a,b,1)
sub('// TypedJoinScan is an ascending inner equi-join on an equal typed leading','// TypedJoinScan selects an ascending equi-join on an equal typed leading')
sub('PrefixFields            int\n\tLeftFields, RightFields','PrefixFields            int\n\tMode                    string // empty/inner, left, semi, anti\n\tLeftFields, RightFields')
sub('// ScanJoin joins two already pinned typed readers, emitting borrowed projected','// ScanJoin joins two already pinned typed readers. Left joins emit nil for an\n// unmatched right side; semi and anti emit just one left row with nil right.\n// It emits borrowed projected')
needle='''	for i := 0; i < q.PrefixFields; i++ {''';sub(needle,'''    mode:=cmp.Or(q.Mode,"inner")
    if mode!="inner"&&mode!="left"&&mode!="semi"&&mode!="anti"{return st,fmt.Errorf("%w: unknown join mode %q",errRecords,mode)}
    one:=mode=="semi"||mode=="anti"
    if one&&len(q.RightFields)>0{return st,fmt.Errorf("%w: %s join has no right projection",errRecords,mode)}
'''+needle)
sub('''rightSel, err := right.pick(q.RightFields, q.Sizes)
	if err != nil {
		return st, err
	}''','''var rightSel *typedSel
    if !one {if rightSel,err=right.pick(q.RightFields,q.Sizes);err!=nil{return st,err}}''')
sub('''sum := sha256.Sum256(wire)
	pos := typedJoinPosition''','''// The original inner token digest is byte-identical. Other modes cannot
    // share that token or one another's continuation.
    if mode!="inner"{wire=append(append(wire,0),mode...)}
    sum:=sha256.Sum256(wire)
    pos:=typedJoinPosition''')
sub('''a.Query != pos.Query || len(a.L) == 0 || len(a.R) == 0''','''a.Query != pos.Query || len(a.L)==0 || mode=="inner"&&len(a.R)==0 || one&&len(a.R)!=0''')
sub('''_, e = right.schema.readTuple(a.R, nil)
		if e != nil {
			return st, e
		}
		x, e := typedJoinPrefix(t.schema, afterL, q.PrefixFields)
		if e != nil {
			return st, e
		}
		y, e := typedJoinPrefix(right.schema, afterR, q.PrefixFields)
		if e != nil || x != y {
			return st, fmt.Errorf("%w: join token pair", errRecords)
		}''','''if afterR!=""{
        _,e=right.schema.readTuple(a.R,nil);if e!=nil{return st,e}
        x,e:=typedJoinPrefix(t.schema,afterL,q.PrefixFields);if e!=nil{return st,e}
        y,e:=typedJoinPrefix(right.schema,afterR,q.PrefixFields);if e!=nil||x!=y{return st,fmt.Errorf("%w: join token pair",errRecords)}
    }''')
sub('''	if afterR != "" {
		rightFrom, err = typedJoinPrefix(right.schema, afterR, q.PrefixFields)
		if err != nil {
			return st, err
		}
	}
	rc, err := typedJoinStart(right, q.PrefixFields, rightFrom)
	if err != nil {
		return st, err
	}''','''    if afterR!=""{rightFrom,err=typedJoinPrefix(right.schema,afterR,q.PrefixFields)}else if afterL!=""{rightFrom,err=typedJoinPrefix(t.schema,afterL,q.PrefixFields)}
    if err!=nil{return st,err}
    rc,err:=typedJoinStart(right,q.PrefixFields,rightFrom);if err!=nil{return st,err}
    if afterL!=""&&afterR==""{
        match:=rc.ok&&rc.prefix==rightFrom
        if mode=="semi"&&!match||(mode=="left"||mode=="anti")&&match{return st,fmt.Errorf("%w: join token presence differs",errRecords)}
    }''')
sub('''emit := func(l *typedJoinCursor, r rowRef) error {
		if l.key == afterL && r.key <= afterR {''','''emit:=func(l *typedJoinCursor,r *rowRef)error{
        if l.key==afterL&&(r==nil||r.key<=afterR){''')
sub('''		if e := rightSel.row(typedPartRow+r.key, r.raw, &rp); e != nil {
			return e
		}''','''        var rightRow *TypedRow
        if r!=nil{if e:=rightSel.row(typedPartRow+r.key,r.raw,&rp);e!=nil{return e};rightRow=&rp}''')
sub('''if e := fn(&lp, &rp); e != nil {''','''if e:=fn(&lp,rightRow);e!=nil{''')
sub('''lastLeft, lastRight = l.key, r.key''','''lastLeft,lastRight=l.key,"";if r!=nil{lastRight=r.key}''')
sub('''for left.ok && rc.ok {
		if err = ctx.Err(); err != nil {
			return st, err
		}
		if left.prefix < rc.prefix {''','''for left.ok {
        if !rc.ok&&(mode=="inner"||mode=="semi"){break}
        if err=ctx.Err();err!=nil{return st,err}
        if !rc.ok||left.prefix<rc.prefix{
            if mode=="left"||mode=="anti"{if e:=emit(left,nil);e==stop{return st,nil}else if e!=nil{return st,e}}''')
needle='''		if q.Limit != 0 && st.Pairs == q.Limit {
			pos.L, pos.R = []byte(lastLeft), []byte(lastRight)
			b, _ := json.Marshal(pos)
			st.Next = base64.RawURLEncoding.EncodeToString(b)
			return st, nil
		}
		prefix := left.prefix'''
sub(needle,'''        if one {
            if mode=="semi"{if e:=emit(left,nil);e==stop{return st,nil}else if e!=nil{return st,e}}
            if err=left.step();err!=nil{return st,err};continue
        }
'''+needle)
sub('emit(left, rowRef{c.key, c.raw})','emit(left, &rowRef{c.key,c.raw})');sub('emit(left, r); e == stop','emit(left, &r); e == stop')
Path(sys.argv[2]).write_text(s)
