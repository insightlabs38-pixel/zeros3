from pathlib import Path
import sys
src,dst=map(Path,sys.argv[1:]);s=src.read_text()
i=s.index('func xmlAppendText(');j=s.index('// xmlAppendElem',i)
original=s[i:j]
f=original.replace('func xmlAppendText(', 'func ma4330AppendXMLText(')
x='\t\tc := s[i]'
assert f.count(x)==1
f=f.replace(x,'''		if i+8<=len(s) {
			v:=binary.LittleEndian.Uint64([]byte(s[i:i+8]))
			if ma4330Plain8(v){i+=8;continue}
		}
'''+x)
f+='''// Boolean has-zero across eight lanes. Borrow can affect mask
// position but not the existence of at least one zero byte.
func ma4330HasZero(v uint64) bool{
	return ((v-0x0101010101010101)&^v&0x8080808080808080)!=0
}

func ma4330Plain8(v uint64) bool{
	const lane=0x0101010101010101
	return v&0x8080808080808080==0 &&
		!ma4330HasZero(v&0x6060606060606060) &&
		!ma4330HasZero(v^lane*'"') && !ma4330HasZero(v^lane*39) &&
		!ma4330HasZero(v^lane*'&') && !ma4330HasZero(v^lane*'<') &&
		!ma4330HasZero(v^lane*'>')
}

'''
s=s[:j]+f+s[j:]
i=s.index('func xmlAppendListKey(');j=s.index('// =============================================================================',i)
f=s[i:j]
x='\tif !urlForm {\n\t\treturn xmlAppendElem(b, name, key)\n\t}'
assert f.count(x)==1
f=f.replace(x,'''	if !urlForm {
		if !ma4330Enable.Load()||len(key)<64{return xmlAppendElem(b,name,key)}
		b=append(b,'<')
		b=append(b,name...)
		b=append(b,'>')
		b=ma4330AppendXMLText(b,key)
		b=append(b,"</"...)
		b=append(b,name...)
		return append(b,'>')
	}''')
dst.write_text(s[:i]+f+s[j:])
