import pathlib,sys
d=pathlib.Path(sys.argv[1])
out=pathlib.Path(sys.argv[2])
out.write_text('package main\nimport("bytes";"compress/flate";"context";"encoding/binary";"errors";"hash/crc32";"io";"sort";"strings")\n'+(d/'codec.go.txt').read_text()+'\n'+(d/'bridge.go.txt').read_text())
