from pathlib import Path
s=Path('studies/5038/reference_test.go').read_text()
s=s.replace('catalogRow5038','catalogRow5058').replace('catalogRows5038','catalogRows5058').replace('TestRecordCatalogRebuild5038','TestRecordCatalogStreaming5058')
s=s.replace('"encoding/hex"','"encoding/hex"\n "encoding/binary"\n "hash"')
a=s.index('func catalogRows5058(');b=s.index('func TestRecordCatalogStreaming5058(',a)
f=s[a:b]
f=f.replace('func catalogRows5058(t *testing.T, a *archiveFile, root archiveRoot, k *volSink) ([]ftRow, int64, int64)', 'func catalogVisit5058(t *testing.T, a *archiveFile, root archiveRoot, k *volSink, visit func(ftRow)) (int64, int64, int64)')
f=f.replace('var rows []ftRow','var count int64\n var prev string')
f=f.replace('if len(rows) > 0 && key <= rows[len(rows)-1].key','if count > 0 && key <= prev')
f=f.replace('rows = append(rows, ftRow{key: key, val: raw})','visit(ftRow{key:key,val:raw});count++;prev=key')
f=f.replace('return rows, keyBytes, valueBytes','return count, keyBytes, valueBytes')
s=s[:a]+f+Path('studies/5058/stream.go.txt').read_text()+'\n'+s[b:]
a=s.index('\t\tdest, e := OpenStore(t.TempDir())');b=s.index('\t\tmust(f.Close())',a)
s=s[:a]+Path('studies/5058/arms.go.txt').read_text()+'\n'+s[b:]
Path('studies/5058/reference_test.go').write_text(s)
