from pathlib import Path
p=Path(__file__).parent/'source'/'zeros3.go';s=p.read_text()
i=s.index('func readJournalBinRoot(');j=s.index('func encodeJournalBinPut(',i)
a=s[i:j]
a='var ma768UUID, ma768ETag bool\n\n'+a.replace('	*id = string(nsAppendUUID(nil, header[1:17]))','''	if ma768UUID {
		var text [36]byte
		*id = string(nsAppendUUID(text[:0], header[1:17]))
	} else {
		*id = string(nsAppendUUID(nil, header[1:17]))
	}''').replace('			*version = string(nsAppendUUID(nil, raw))','''			if ma768UUID {
				var text [36]byte
				*version = string(nsAppendUUID(text[:0], raw))
			} else {
				*version = string(nsAppendUUID(nil, raw))
			}''').replace('		*etag = hex.EncodeToString(r.take(16))','''		raw := r.take(16)
		if ma768ETag {
			var text [32]byte
			n := hex.Encode(text[:], raw)
			*etag = string(text[:n])
		} else {
			*etag = hex.EncodeToString(raw)
		}''')
assert a.count('if ma768UUID')==2 and a.count('if ma768ETag')==1
p.unlink();p.write_text(s[:i]+a+s[j:])
