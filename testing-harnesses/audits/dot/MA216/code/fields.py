from pathlib import Path
p=Path("work/zeros3.go");s=p.read_text()
a=s.index("func (s *Store) renderListContents163(")
b=s.index("func (srv *Server) handleListObjectsV2(",a)
f=s[a:b]
old="""	var order []listMetadataLocation163
	render := func(i int, stamp time.Time) {
		obj := rows[i]
		dst[i] = xmlContent{Key: enc(obj.key), LastModified: iso8601(stamp), ETag: `"` + obj.entry.etag + `"`, Size: obj.entry.size, StorageClass: "STANDARD"}
	}"""
assert f.count(old)==1
f=f.replace(old,"""	var order []listMetadataLocation163
	var lastStampText, lastETag, lastQuoted string
	var lastSeconds int64
	var lastMillis int
	var haveStamp, haveETag bool
	render := func(i int, stamp time.Time) {
		obj := rows[i]
		var stampText, quoted string
		if ma216Stamp {
			s, ms := stamp.Unix(), stamp.Nanosecond()/1e6
			if !haveStamp || s != lastSeconds || ms != lastMillis {
				lastStampText = iso8601(stamp)
				lastSeconds, lastMillis, haveStamp = s, ms, true
			}
			stampText = lastStampText
		} else {
			stampText = iso8601(stamp)
		}
		if ma216ETag {
			if !haveETag || lastETag != obj.entry.etag {
				lastETag, haveETag = obj.entry.etag, true
				lastQuoted = `"` + lastETag + `"`
			}
			quoted = lastQuoted
		} else {
			quoted = `"` + obj.entry.etag + `"`
		}
		dst[i] = xmlContent{Key: enc(obj.key), LastModified: stampText, ETag: quoted, Size: obj.entry.size, StorageClass: "STANDARD"}
	}""")
s=s[:a]+"var ma216Stamp, ma216ETag bool\n\n"+f+s[b:]
p.write_text(s)
