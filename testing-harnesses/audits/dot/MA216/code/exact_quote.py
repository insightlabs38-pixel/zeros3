import pathlib,sys
s=pathlib.Path(sys.argv[1]).read_text()
i=s.index('func (s *Store) renderListContents163')
old='''	var order []listMetadataLocation163
	render := func(i int, stamp time.Time) {
		obj := rows[i]
		dst[i] = xmlContent{Key: enc(obj.key), LastModified: iso8601(stamp), ETag: `"` + obj.entry.etag + `"`, Size: obj.entry.size, StorageClass: "STANDARD"}
	}'''
new='''	var order []listMetadataLocation163
	var lastETag, lastQuoted string
	render := func(i int, stamp time.Time) {
		obj := rows[i]
		// Adjacent keys can have the same ETag. Retain just one quoted value for this response.
		if lastQuoted == "" || lastETag != obj.entry.etag {
			lastETag = obj.entry.etag
			lastQuoted = `"` + lastETag + `"`
		}
		dst[i] = xmlContent{Key: enc(obj.key), LastModified: iso8601(stamp), ETag: lastQuoted, Size: obj.entry.size, StorageClass: "STANDARD"}
	}'''
s1,s2=s[:i],s[i:]
assert s2.count(old)==1
pathlib.Path(sys.argv[2]).write_text(s1+s2.replace(old,new,1))
