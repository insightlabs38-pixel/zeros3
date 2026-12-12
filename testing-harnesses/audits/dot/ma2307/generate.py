from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func scanPackLayout(');b=s.index('\nfunc isPackFileName(',a);q=s[a:b]
start=q.index(' {\n')
decl=q[:start]
newdecl=decl.replace('func scanPackLayout(', 'func ma2307ScanPackLayout(').replace('e *packEntry) error) (','e *packEntry) error, observed *uint32) (')
assert newdecl!=decl and 'observed' in newdecl
q=decl+''' {
 return ma2307ScanPackLayout(f,size,br,start,visit,nil)
}

'''+newdecl+q[start:]
end='\treturn bodySHA, nil\n}'
assert q.count(end)==1
q=q.replace(end,''' if observed!=nil{*observed=crc}
 return bodySHA,nil
}''')
s=s[:a]+q+s[b:]
a=s.index('func verifyPackStaged(');b=s.index('\n\t// Record runs',a);q=s[a:b]
q=q.replace('n := 0\n\tfooterSHA, err := scanPackLayout(','''n := 0
 var verifiedIndexCRC uint32
 footerSHA, err := ma2307ScanPackLayout(''')
q=q.replace('\t\treturn nil\n\t})','\t\treturn nil\n\t}, &verifiedIndexCRC)',1)
x=q.index('\tindexCRC := uint32(0)');y=q.index('\n\tfooterOff :=',x)
old=q[x:y].replace('indexCRC := uint32(0)','indexCRC = 0')
q=q[:x]+'''indexCRC:=verifiedIndexCRC
 if !ma2307UseVerified.Load(){
'''+old+'''
 }
'''+q[y:]
p.write_text(s[:a]+'var ma2307UseVerified atomic.Bool\n'+q+s[b:])
