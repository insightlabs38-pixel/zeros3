import pathlib,sys
s=pathlib.Path(sys.argv[1]).read_text();a=s.index('const repSNFragmentSize');z=s.index('// Port source: zeros3-z3/thriftcompactz3/compact.go',a);pathlib.Path(sys.argv[2]).write_text('package main\nimport("bytes";"encoding/binary";"hash/crc32";"errors";"fmt";"io";"sync")\n'+s[a:z])
