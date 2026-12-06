from pathlib import Path
p=Path("work/zeros3.go");s=p.read_text()
s=s.replace("type runCursor struct {","var ma199Mode int // lab only\n\ntype runCursor struct {\n\tscratch [locRunRow]byte",1)
a=s.index("func (c *runCursor) read()");b=s.index("\n// advance",a)
f=s[a:b].replace("\tvar row [locRunRow]byte\n","",1)
r="""		if _, err := io.ReadFull(c.br, row[:]); err != nil {
			c.err = err
			return false
		}
		if err := getLocRunRow(row[:], &c.pend); err != nil {"""
v="""		var data []byte
		var err error
		switch ma199Mode {
		case 1, 3: // persistent scratch baseline
			data=c.scratch[:]
			_,err=io.ReadFull(c.br,data)
		case 2, 4: // borrowed immutable reader bytes
			data,err=c.br.Peek(locRunRow)
		default:
			var row [locRunRow]byte
			data=row[:]
			_,err=io.ReadFull(c.br,data)
		}
		if err != nil{
			if err==io.EOF && len(data)>0 && (ma199Mode==2||ma199Mode==4) {err=io.ErrUnexpectedEOF}
			c.err=err
			return false
		}
		err=getLocRunRow(data,&c.pend)
		if ma199Mode==2||ma199Mode==4 {c.br.Discard(locRunRow)}
		if err != nil {"""
assert r in f; s=s[:a]+f.replace(r,v,1)+s[b:]
a=s.index("func (w *locRunWriter) add(");b=s.index("func (w *locRunWriter) abort",a);f=s[a:b]
r="""	putLocRunRow(w.row[:], r)
	if _, err := w.w.Write(w.row[:]); err != nil {"""
v="""	data:=w.row[:]
	if ma199Mode==3 || ma199Mode==4 {
		if b:=w.w.AvailableBuffer();cap(b)>=locRunRow {data=b[:locRunRow]}
	}
	putLocRunRow(data, r)
	if _, err := w.w.Write(data); err != nil {"""
assert r in f;p.write_text(s[:a]+f.replace(r,v,1)+s[b:])
