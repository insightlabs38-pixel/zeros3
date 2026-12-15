from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('func readBulkDescriptors(')
j=s.index('// handleBulkFetch streams',i)
v=s[i:j]
before='\tvar recs []bulkRecord'
assert v.count(before)==1
v=v.replace(before,'''	// Reserve no more than the authenticated body actually carries.
	// The reader still checks every descriptor and the exact frame tail.
	recs := make([]bulkRecord, 0, min(int(br.left), (len(body)-bulkHeaderLen)/bulkDescLen))''')
before='''	missing := make([]bulkRecord, 0)
	var total int64
	for _, rec := range recs {
		if rec.dup {
			continue
		}
		if _, err := srv.store.casStatOrVirtual(rec.sum); err != nil {
			missing = append(missing, rec)
			total += int64(rec.length)
		}
	}
	out := appendBulkHeader(make([]byte, 0, bulkHeaderLen+bulkDescLen*len(missing)), bulkKindMissing, len(missing), total)
	for _, rec := range missing {
		out = appendBulkDesc(out, rec.sum, rec.length)
	}'''
after='''	out := make([]byte, bulkHeaderLen)
	var count int
	var total int64
	for _, rec := range recs {
		if rec.dup {
			continue
		}
		if _, err := srv.store.casStatOrVirtual(rec.sum); err != nil {
			out = appendBulkDesc(out, rec.sum, rec.length)
			count++
			total += int64(rec.length)
		}
	}
	appendBulkHeader(out[:0], bulkKindMissing, count, total)'''
assert v.count(before)==1
b.write_text(s[:i]+v.replace(before,after)+s[j:])
