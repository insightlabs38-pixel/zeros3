import pathlib, re, sys
a,b=map(pathlib.Path, sys.argv[1:])
s=a.read_text().replace('package floatprobe', 'package main',1)
names = 'Encoder Decoder Encode Decode shuffled unshuffled deltaExact undoDelta MaxItems headerBytes endBytes ErrFrame scale'.split()
b.write_text(re.sub(r'\b('+'|'.join(names)+r')\b',lambda m:'lr293'+m[0],s))
