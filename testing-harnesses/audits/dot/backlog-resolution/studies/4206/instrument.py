import pathlib,hashlib,sys
p=pathlib.Path(sys.argv[1]);b=p.read_bytes()
assert hashlib.sha256(b).hexdigest()=='f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69'
anchor=b'c.mu.Lock()\n\te := c.m[sha]\n\tif e == nil {'
assert b.count(anchor)==1
b=b.replace(anchor,b'c.mu.Lock()\n\te := c.m[sha]\n\tif backlog4206Hook != nil { backlog4206Hook(c, sha, e) }\n\tif e == nil {')
pathlib.Path(sys.argv[2]).write_bytes(b)
