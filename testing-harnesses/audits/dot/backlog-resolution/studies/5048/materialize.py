import pathlib,sys,difflib,hashlib
p=pathlib.Path(sys.argv[1]);b=p.read_bytes();assert hashlib.sha1(b'blob '+str(len(b)).encode()+b'\0'+b).hexdigest()=='6f5741f0d18cad7c1c7cc4a8ace186d51525c23b'
old=s=b.decode();a='''case 1:
		return repSNEncodeRef(b), nil'''
z='''case 1:
		// The reference encoder has 16-bit fragment positions. A larger page
		// is one Snappy stream over independent 64 KiB fragments, not one fragment.
		if len(b) > repSNFragmentSize {
			return repSNEncodeFragments(b, repSNEncodeRef), nil
		}
		return repSNEncodeRef(b), nil'''
assert s.count(a)==1;s=s.replace(a,z)
print(''.join(difflib.unified_diff(old.splitlines(keepends=True),s.splitlines(keepends=True),'a/zeros3.go','b/zeros3.go')),end='')
