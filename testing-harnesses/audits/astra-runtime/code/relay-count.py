"""After shapeq.py on BS. Count only actual producer and consumer paths.
Expired means a matching weak pointer was cleared before transfer."""
from pathlib import Path
import sys
out=Path(sys.argv[1])
s=(out/'zeros3.go').read_text()
def edit(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
extra='offered requested expired accepted transferred'.split()
edit('var shapeQ struct {','var shapeQ struct { '+', '.join(extra)+' atomic.Int64\n')
a='= xdRelay{k, c.tag, c.agen, w}'
edit(a,a+';shapeQ.offered.Add(1)')
a='func (c *authCtx) takeLiteral(k xdProgKey) *xdProg {'
edit(a,a+'\nshapeQ.requested.Add(1)')
a='''return w.Value()
}

// xdProgCache'''
edit(a,'''p:=w.Value()
if p==nil {shapeQ.expired.Add(1)}else{shapeQ.accepted.Add(1);shapeQ.transferred.Add(p.span)}
return p
}

// xdProgCache''')
(out/'zeros3.go').write_text(s)
p=out/'zeros3_astra_lab_test.go'
s=p.read_text()
edit('shapeQ.plainCopy.Load()', 'shapeQ.plainCopy.Load(),'+','.join('shapeQ.'+n+'.Load()' for n in extra))
edit(' xorCopy plainCopy"', ' xorCopy plainCopy '+' '.join(extra)+'"')
p.write_text(s)
