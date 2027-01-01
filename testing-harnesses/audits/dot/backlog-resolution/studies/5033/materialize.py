import difflib,pathlib,sys,hashlib
p=pathlib.Path(sys.argv[1]);b=p.read_bytes();assert hashlib.sha1(b'blob '+str(len(b)).encode()+b'\0'+b).hexdigest()=='6f5741f0d18cad7c1c7cc4a8ace186d51525c23b'
s=b.decode();old=s
a='''// modification time are unchanged is not read. A changed file keeps its inode number. Nothing is durable before the'''
z='''// modification time are unchanged is not read, except a nonempty file at the Unix epoch (a common reproducible-build
// placeholder). A changed file keeps its inode number. Nothing is durable before the'''
assert s.count(a)==1;s=s.replace(a,z)
a='read := created || y.opt.Checksum || old.Size != fi.Size() || !old.Mtime.Equal(fi.ModTime())'
z='''// Archive producers may use the Unix epoch as a fixed placeholder, not an indication of unchanged content.
	// Other equal-size/equal-time changes still require the explicit Checksum option.
	read := created || y.opt.Checksum || old.Size != fi.Size() || !old.Mtime.Equal(fi.ModTime()) ||
		(fi.Size() != 0 && fi.ModTime().Equal(time.Unix(0, 0)))'''
assert s.count(a)==1;s=s.replace(a,z)
print(''.join(difflib.unified_diff(old.splitlines(keepends=True),s.splitlines(keepends=True),'a/zeros3.go','b/zeros3.go')),end='')
