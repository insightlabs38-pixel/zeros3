from pathlib import Path
s=Path('ma3506/ma3506_test.go').read_text().replace('MA3506','MA3512').replace('"crypto/sha256"','"crypto/sha256"\n"encoding/xml"')
pure=Path('ma3502/ma3502_test.go').read_text().split('func ma3502Reference',1)[1].split('func TestMA3502SignedRosterReopens',1)[0]
s+='\nfunc ma3502Reference'+pure
s=s.replace('MA3502','MA3512').replace('ma3502Reference','ma3512Reference')
s=s.replace('before := get(ts)','''before := get(ts)
	if !bytes.Equal(before,ma3512Reference(t,s.ListBuckets())) {t.Fatal("below threshold differs from stock XML schema")}''')
s=s.replace('wide := get(ts)','''wide := get(ts)
	if !bytes.Equal(wide,ma3512Reference(t,s.ListBuckets())) {t.Fatal("at threshold differs from stock XML schema")}''')
assert s.count('stock XML schema')==2
Path('ma3512/ma3512_test.go').write_text(s)
