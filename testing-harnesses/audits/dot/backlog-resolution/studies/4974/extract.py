import pathlib,sys,hashlib
source=pathlib.Path(sys.argv[1]).read_text()
assert hashlib.sha1(b'blob '+str(len(source.encode())).encode()+b'\0'+source.encode()).hexdigest()=='3f1561c4500a972652d94a89d621b5d12eca2a33'
a=source.index('var gearTable = buildGearTable()')
z=source.index('// =============================================================================',a)
s=source[a:z]
c=source[source.index('\tcdcMinChunkSize    = 16 * 1024'):source.index('\n\t// Journal v1 frame layout',source.index('\tcdcMinChunkSize    = 16 * 1024'))]
pathlib.Path(sys.argv[2]).write_text('package main\nimport("crypto/sha256";"encoding/binary";"fmt")\nconst(\n'+c+'\ncdcMaskLookback=16\n)\n'+s)
