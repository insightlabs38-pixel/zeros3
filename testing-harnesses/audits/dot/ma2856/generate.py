from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func readPackIndexIdentity(');b=s.index('func scanPackLayout(',a)
v=s[a:b]
body=v.replace('func readPackIndexIdentity(f io.ReaderAt, size int64)', 'func ma2856ReadIdentity(f io.ReaderAt, size int64, scratch *[max(packHeaderSize, packFooterSize)]byte)',1)
body=body.replace('var hdr [packHeaderSize]byte','hdr := scratch[:packHeaderSize]',1).replace('var ft [packFooterSize]byte','ft := scratch[:packFooterSize]',1)
a=s.index('func (rs *locRunSet) identity(');b=s.index('func (rs *locRunSet) close()',a)
copy=s[a:b].replace(') identity(t tier, id, path string)',') ma2856Identity(t tier, id, path string, scratch *[max(packHeaderSize, packFooterSize)]byte)',1).replace('readPackIndexIdentity(f, size)','ma2856ReadIdentity(f, size, scratch)',1)
Path(sys.argv[2]).write_text(s[:b]+body+copy+s[b:])
