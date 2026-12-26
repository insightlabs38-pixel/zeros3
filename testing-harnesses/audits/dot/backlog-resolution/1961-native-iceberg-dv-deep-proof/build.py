import pathlib,sys,difflib,subprocess,re
base=pathlib.Path(sys.argv[1]);d=pathlib.Path(sys.argv[2]);s=base.read_text();o=s
def one(a,b):
 global o
 assert o.count(a)==1,(a[:100],o.count(a));o=o.replace(a,b,1)
ref=(d.parent/'1960/variant-lazy/proof.go').read_text()
ref=ref[ref.index('type proofDecoder'):];rename={'proofDecoder':'bergDVDecoder','proofScratch':'bergDVScratch','grow32':'bergDVGrow32','grow8':'bergDVGrow8','DVProof':'bergDVProof','Blob':'bergDVBlob','Reference':'bergDVReference','readExact':'bergDVReadExact','PuffinProof':'bergPuffinProof'}
for a,b in rename.items():ref=re.sub(r'\b'+a+r'\b',b,ref)
ref=ref.replace('errors', 'errors') # no code outside the independent proof
# The actual parser accepts uncompressed and standard content-sized LZ4 footer.
ref=ref.replace('binary.LittleEndian.Uint32(tail[4:]) != 0','binary.LittleEndian.Uint32(tail[4:]) &^ uint32(1) != 0')
ref=ref.replace('var meta struct {','if tail[4]&1!=0 {var e error;raw,e=bergDVLZ4Footer(raw,footerBudget);if e!=nil{return e}}\n\tvar meta struct {')
one('func bergVerify(cfg syncClientConfig, uri string, deep bool)',ref+'\n'+(d/'lz4-footer.txt').read_text()+'\nfunc bergVerify(cfg syncClientConfig, uri string, deep bool)')
one('records, size    int64\n\t}','records, size    int64\n\t\tdvOffset,dvLength int64\n\t}')
one('e.records, _ = file.long(103, "record_count")','''e.records, _ = file.long(103, "record_count")
		if e.role()==roleVectors {
			var offOK,lenOK,countOK bool
			e.dvOffset,offOK=file.long(144,"content_offset")
			e.dvLength,lenOK=file.long(145,"content_size_in_bytes")
			e.records,countOK=file.long(103,"record_count")
			if !offOK||!lenOK||!countOK||e.of==""||e.dvOffset<4||e.dvLength<20||e.records<0{return fmt.Errorf("%w: incomplete deletion vector reference at %s",errBergDamaged,e.path)}
		}''')
one('count map[string]map[string][2]int64 // manifest, role: files and records','count map[string]map[string][2]int64 // manifest, role: files and records\n\tvectors map[string][]bergDVReference // physical Puffin path to live historical manifest references')
one('t := &bergState{path: name, raw: raw, files: map[string]*IcebergFile{}, lists: map[int64][]bergManifest{}, count: map[string]map[string][2]int64{}}','t := &bergState{path: name, raw: raw, files: map[string]*IcebergFile{}, lists: map[int64][]bergManifest{}, count: map[string]map[string][2]int64{},vectors:map[string][]bergDVReference{}}\n\tvectorManifests:=map[string][]bergDVReference{}')
one('for _, e := range files {\n\t\t\tif err := add(IcebergFile{Path: e.path, Role: e.role(), records: e.records}, e.size);','''for _, e := range files {
			if e.role()==roleVectors{
				r:=bergDVReference{Path:e.of,Offset:e.dvOffset,Length:e.dvLength,Cardinality:uint64(e.records),DataRows:-1}
				t.vectors[e.path]=append(t.vectors[e.path],r)
				vectorManifests[l[i]]=append(vectorManifests[l[i]],r)
			}
			if err := add(IcebergFile{Path: e.path, Role: e.role(), records: e.records}, e.size);''')
a=o.index('for _, x := range slices.Concat(t.md.Statistics, t.md.Partitions) {',o.index('func bergWalk('))
z=a+len('for _, x := range slices.Concat(t.md.Statistics, t.md.Partitions) {')
o=o[:a]+'''for _, ms:=range t.lists{
		seen:=map[string]bool{}
		for _,m:=range ms{for _,r:=range vectorManifests[m.path]{
			if seen[r.Path]{return nil,fmt.Errorf("%w: multiple deletion vectors for %s in one snapshot",errBergDamaged,r.Path)}
			seen[r.Path]=true
		}}
	}
	for _, x := range slices.Concat(t.md.Statistics, t.md.Partitions) {'''+o[z:]
one('Footers   int            `json:"parquet_footers"`','Footers   int            `json:"parquet_footers"`\n\tDeletionVectors int `json:"deletion_vectors_verified,omitempty"`')
one('if f.Role != roleData || !strings.HasSuffix(f.Path, ".parquet") {','''if deep&&f.Role==roleVectors {
			refs:=slices.Clone(t.vectors[f.Path])
			unique:=map[int64]bool{}
			for j:=range refs{
				r:=&refs[j]
				if data:=t.files[r.Path];data!=nil&&data.Role==roleData{r.DataRows=data.records}else{bad("%s: deletion vector references absent data file %s",f.Path,r.Path);return nil}
				unique[r.Offset]=true
			}
			if e:=bergPuffinProof(bergDVRemoteReader{d},f.Size,bergObjectMax,refs);e!=nil{bad("%s: deletion vector proof: %v",f.Path,e)}else{
				mu.Lock();c.DeletionVectors+=len(unique);mu.Unlock()
			}
		}
		if f.Role != roleData || !strings.HasSuffix(f.Path, ".parquet") {''')
o=subprocess.run(['gofmt'],input=o,text=True,capture_output=True,check=True).stdout
(d/'native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),o.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
