import pathlib,sys
p=pathlib.Path(sys.argv[1]);s=p.read_text()
a="m.written += int64(len(b))\n\treturn at, crc32.Checksum(b, castagnoliTable), nil"
b="m.written += int64(len(b))\n\ttraceSpill5388(true, at, int(size))\n\treturn at, crc32.Checksum(b, castagnoliTable), nil"
assert s.count(a)==1;s=s.replace(a,b)
a="m.holes[size] = append(m.holes[size], at)\n}"
b="m.holes[size] = append(m.holes[size], at)\n\ttraceSpill5388(false, at, int(size))\n}"
assert s.count(a)==1;p.write_text(s.replace(a,b))
