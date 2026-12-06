from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
mode=sys.argv[3].split('-')
a=s.index('// checkContentRange accepts')
b=s.index('\n// getInto fetches',a)
legacy=s[a:b].replace('func checkContentRange(', 'func legacyRange131(')
if mode!=['base']:
 s=s[:a]+'''// appendRemoteRangeBounds adds the shared decimal spelling used by
// outbound Range and inbound Content-Range without changing either wire form.
func appendRemoteRangeBounds(b []byte,off,last int64) []byte {
 b=strconv.AppendInt(b,off,10)
 b=append(b,'-')
 return strconv.AppendInt(b,last,10)
}

'''+s[a:]
if 'expect' in mode:
 i=s.index('func checkContentRange(')
 i=s.index('\n',i)+1
 s=s[:i]+'''\t// Most replies return the exact bounds we just requested. Keep the
\t// existing parser for classifying all mismatches and diagnostics.
\tvar expected [80]byte
\twire:=appendRemoteRangeBounds(append(expected[:0],"bytes "...),off,off+n-1)
\twire=strconv.AppendInt(append(wire,'/'),size,10)
\tif h==string(wire){return nil}
'''+s[i:]
if 'send' in mode:
 a=s.index('func (r *remoteStore) getInto(')
 b=s.index('\n// stream reads',a)
 x=s[a:b]
 old='\thdr := map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", off, off+n-1)}'
 assert x.count(old)==1
 x=x.replace(old,'''\tvar rangeText [64]byte
\thdr := map[string]string{"Range": string(appendRemoteRangeBounds(append(rangeText[:0],"bytes="...),off,off+n-1))}''')
 s=s[:a]+x+s[b:]
Path(sys.argv[2]).write_text(s)
Path(sys.argv[4]).write_text('package main\nimport "fmt"\n'+legacy)
