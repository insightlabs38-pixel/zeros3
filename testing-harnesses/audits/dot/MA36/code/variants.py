"""Exact run-reader experiments; only the byte acquisition and buffer sizing vary."""
import argparse,pathlib,re
p=argparse.ArgumentParser()
p.add_argument('source',type=pathlib.Path)
p.add_argument('dest',type=pathlib.Path)
p.add_argument('lane',choices=['screen','owned','peek','capped','owned-capped','peek-capped'])
a=p.parse_args()
s=a.source.read_text()
i=s.index('type runCursor struct {')
j=s.index('\n// levelCursor',i)
base=s[i:j]
def mod(lane):
    z=base
    if lane.startswith('owned'):
        z=z.replace('br   *bufio.Reader','br   *bufio.Reader\n\trow [locRunRow]byte',1)
        z=z.replace('\tvar row [locRunRow]byte\n','',1).replace('row[:]', 'c.row[:]')
    if lane.startswith('peek'):
        beg=z.index('\tvar row [locRunRow]byte')
        s1=z.index('\t\tif err := c.lv.run.checkRow',beg)
        z=z[:beg]+'''	for c.next < uint32(c.lv.run.count) {
		i := c.next
		c.next++
		row, err := c.br.Peek(locRunRow)
		if err != nil {
			// ReadFull consumes a partial row and converts partial EOF.
			if len(row) != 0 {
				c.br.Discard(len(row))
				if err == io.EOF {
					err = io.ErrUnexpectedEOF
				}
			}
			c.err = err
			return false
		}
		err = getLocRunRow(row, &c.pend)
		c.br.Discard(locRunRow) // Peek proved this row is already buffered.
		if err != nil {
			c.err = err
			return false
		}
'''+z[s1:]
    if lane.endswith('capped'):
        old='''	c := &runCursor{lv: lv, br: bufio.NewReaderSize(io.NewSectionReader(lv.run.f, locRunHeader, int64(lv.run.count)*locRunRow), 256<<10)}'''
        new='''	n := int64(lv.run.count) * locRunRow
	c := &runCursor{lv: lv, br: bufio.NewReaderSize(io.NewSectionReader(lv.run.f, locRunHeader, n), int(min(n, 256<<10)))}'''
        assert old in z
        z=z.replace(old,new)
    return z
if a.lane!='screen':
    a.dest.write_text(s[:i]+mod(a.lane)+s[j:])
else:
    out='package main\n\nimport ("bufio"; "bytes"; "errors"; "io"; "slices")\n\n'
    for lane in ['stock','owned','peek','capped','owned-capped','peek-capped']:
        name=''.join(x.title() for x in lane.split('-'))
        out+=re.sub(r'\brunCursor\b','ma36'+name+'Cursor',mod(lane).replace('newRunCursor','ma36New'+name))
        out+='''func (c *ma36NAMECursor) group() []locRec { return c.head }
func (c *ma36NAMECursor) step() { c.advance() }
func (c *ma36NAMECursor) terminal() (uint32,error){return c.next,c.err}
func (c *ma36NAMECursor) partial(br *bufio.Reader){c.br=br;c.next=0;c.head=nil;c.have=false;c.started=false;c.err=nil;c.advance()}
'''.replace("NAME",name)
    a.dest.write_text(out)
