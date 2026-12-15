from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('func projectionChangedKeys(')
j=s.index('type projectionCacheEntry',i)
p=s[i:j]
old='if _, err := decodeJournalBinPut(rec.payload, &p); err != nil {'
assert p.count(old)==1
p=p.replace(old,'''var prev journalArchivedVersionPayload
				var prevSum [32]byte
				if _, _, err := decodeJournalBinPutTo(rec.payload, &p, &prev, &prevSum, nil, nil); err != nil {''')
old='p, err := decodeJournalBinDelete(rec.payload)\n\t\t\t\tif err != nil {'
assert p.count(old)==1
p=p.replace(old,'''var p journalDeleteObjectPayloadV2
				if _, err := decodeJournalBinDeleteTo(rec.payload, &p, nil, nil); err != nil {''')
b.write_text(s[:i]+p+s[j:])
