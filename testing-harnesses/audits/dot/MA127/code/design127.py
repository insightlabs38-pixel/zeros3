from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
mode=sys.argv[3]
def sub(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b,1)
if 'lazy' in mode:
 sub('''func newPackCompressor() *packCompressor {
	fw, err := flate.NewWriter(io.Discard, packDeflateLevel)
	if err != nil {
		panic(err)
	}
	return &packCompressor{fw: fw}
}''','''func newPackCompressor() *packCompressor { return &packCompressor{} }''')
 sub('''	c.fw.Reset(&c.out)
	if _, err := c.fw.Write(data);''','''	if c.fw == nil {
		fw,err:=flate.NewWriter(io.Discard,packDeflateLevel)
		if err!=nil{panic(err)}
		c.fw=fw
	}
	c.fw.Reset(&c.out)
	if _, err := c.fw.Write(data);''')
if 'half' in mode or 'flat' in mode:
 a=s.index('type pdContext struct')
 b=s.index('type pdParams struct',a)
 h=s[a:b]
 h=h.replace('[]int32','[]uint16').replace('int32(i + 1)','uint16(i + 1)')
 if 'flat' in mode:
  x='c := &pdContext{data: dict, head: make([]uint16, 1<<pdHashBits), prev: make([]uint16, len(dict))}'
  assert h.count(x)==1
  h=h.replace(x,'''const n=1<<pdHashBits
	cells:=make([]uint16,n+len(dict))
	c:=&pdContext{data:dict,head:cells[:n:n],prev:cells[n:]}''')
 s=s[:a]+h+s[b:]
Path(sys.argv[2]).write_text(s)
