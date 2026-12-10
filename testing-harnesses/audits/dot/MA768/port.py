from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
i=s.index('func readJournalBinRoot(');j=s.index('func encodeJournalBinPut(',i)
a=s[i:j]
before='	*id = string(nsAppendUUID(nil, header[1:17]))'
after='	var text [36]byte\n\t*id = string(nsAppendUUID(text[:0], header[1:17]))'
assert a.count(before)==1 and a.count('string(nsAppendUUID(nil, raw))')==1
p.write_text(s[:i]+a.replace(before,after).replace('string(nsAppendUUID(nil, raw))','string(nsAppendUUID(text[:0], raw))')+s[j:])
