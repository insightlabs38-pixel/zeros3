from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
m=set(sys.argv[3].split(','))
def swap(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)
def patch(fn,a,b):
    global s
    i=s.index(fn);j=s.find('\nfunc ',i+1)
    if j<0:j=len(s)
    old=s[i:j]
    assert old.count(a)==1,(fn,a,old.count(a))
    s=s[:i]+old.replace(a,b)+s[j:]
if 'local-plan' in m:
    fn='func buildSyncPlan'
    patch(fn,'seen := make(map[string]bool, len(chunks))\n\t','')
    patch(fn,'if seen[c.SHA256] {','if _, seen := plan.offsetBySHA[c.SHA256]; seen {')
    patch(fn,'\n\t\tseen[c.SHA256] = true','')
if 'remote-plan' in m:
    swap('// negotiateSyncMissing runs A4', '''// buildRemoteSyncPlan retains ordered occurrences and first descriptions
// without making a local offset map that a remote operation cannot use.
func buildRemoteSyncPlan(chunks []syncChunkDescriptor, total int64) syncPlan {
	plan := syncPlan{ordered: make([]syncLocalChunk, len(chunks)), logicalBytes: total}
	seen := make(map[string]bool, len(chunks))
	for i, c := range chunks {
		plan.ordered[i] = syncLocalChunk{SHA256: c.SHA256, Length: c.Length}
		if !seen[c.SHA256] {
			seen[c.SHA256] = true
			plan.unique = append(plan.unique, c)
		}
	}
	return plan
}

// negotiateSyncMissing runs A4''')
    patch('func planReplication','''chunks := make([]syncLocalChunk, len(desc.Chunks))
	for i, c := range desc.Chunks {
		chunks[i] = syncLocalChunk{SHA256: c.SHA256, Length: c.Length}
	}
	plan := buildSyncPlan(chunks, desc.Size)''','plan := buildRemoteSyncPlan(desc.Chunks, desc.Size)')
if 'size-work' in m:
    fn='func uploadMissingSyncChunks('
    patch(fn,'items := make([]transferWork, 0, len(plan.unique))','items := make([]transferWork, 0, min(len(plan.unique), len(missing)))')
    patch(fn,'\n\t\titems = append(items, transferWork{','\n\t\tuploadedBytes += d.Length\n\t\titems = append(items, transferWork{')
    patch(fn,'''for _, item := range items {
		uploadedBytes += item.Length
	}
	''','')
    fn='func relayBulkChunks'
    patch(fn,'for _, batch := range planBulkBatches(want, pol) {','''for _, batch := range planBulkBatches(want, pol) {
		length := bulkDescriptorBytes(batch)
		size := length + int64(bulkHeaderLen+bulkDescLen*len(batch))''')
    patch(fn,'Length: bulkDescriptorBytes(batch),','Length: length,')
    patch(fn,'\n\t\t\t\tsize := bulkFrameSize(bulkKindData, batch)','')
    fn='func uploadMissingSyncChunksBulk'
    patch(fn,'for _, batch := range planBulkBatches(want, pol) {','''for _, batch := range planBulkBatches(want, pol) {
		length := bulkDescriptorBytes(batch)
		size := length + int64(bulkHeaderLen+bulkDescLen*len(batch))''')
    patch(fn,'Length: bulkDescriptorBytes(batch),','Length: length,')
    patch(fn,'\n\t\t\t\tsize := bulkFrameSize(bulkKindData, batch)','')
    patch(fn,'appendBulkHeader(buf, bulkKindData, len(batch), bulkDescriptorBytes(batch))','appendBulkHeader(buf, bulkKindData, len(batch), length)')
if 'digest-only' in m:
    swap('func normalizedSyncDigest(hexDigest string, length int64) ([32]byte, string, error) {','''func normalizedSyncDigest(hexDigest string, length int64) ([32]byte, string, error) {
	sum, err := validatedSyncDigest(hexDigest, length)
	if err != nil {
		return sum, "", err
	}
	return sum, hex.EncodeToString(sum[:]), nil
}

func validatedSyncDigest(hexDigest string, length int64) ([32]byte, error) {''')
    fn='func validatedSyncDigest'
    patch(fn,'return sum, "", fmt.Errorf("invalid chunk digest:', 'return sum, fmt.Errorf("invalid chunk digest:')
    patch(fn,'return sum, "", fmt.Errorf("invalid chunk length', 'return sum, fmt.Errorf("invalid chunk length')
    patch(fn,'return sum, hex.EncodeToString(sum[:]), nil','return sum, nil')
    for fn in ['func encodeBulkDescriptors', 'func uploadMissingSyncChunksBulk']:
        patch(fn,'sum, _, err := normalizedSyncDigest(d.SHA256, d.Length)','sum, err := validatedSyncDigest(d.SHA256, d.Length)')
if 'fetch-match' in m:
    fn='func fetchBulkChunks'
    patch(fn,'if hex.EncodeToString(rec.sum[:]) != strings.ToLower(d.SHA256) || int64(rec.length) != d.Length {','''at := bulkHeaderLen + i*bulkDescLen
		if !bytes.Equal(rec.sum[:], req[at:at+32]) || int64(rec.length) != d.Length {''')
if 'fetch-pool' in m:
    swap('func fetchBulkChunks(','''var bulkClientReadBuffers = sync.Pool{New: func() any {
	p := make([]byte, maxSyncChunkBytes)
	return &p
}}

func fetchBulkChunks(''')
    patch('func fetchBulkChunks','scratch := make([]byte, maxSyncChunkBytes)','''scratchPtr := bulkClientReadBuffers.Get().(*[]byte)
	defer bulkClientReadBuffers.Put(scratchPtr)
	scratch := *scratchPtr''')
if 'fetch-bounded' in m:
    swap('func fetchBulkChunks(', 'var bulkClientReadBuffers = make(chan []byte, maxBulkWorkers)\n\nfunc fetchBulkChunks(')
    patch('func fetchBulkChunks','scratch := make([]byte, maxSyncChunkBytes)', 'var scratch []byte\n\tselect {\n\tcase scratch = <-bulkClientReadBuffers:\n\tdefault:\n\t\tscratch = make([]byte, maxSyncChunkBytes)\n\t}\n\tdefer func() {\n\t\tselect {\n\t\tcase bulkClientReadBuffers <- scratch:\n\t\tdefault:\n\t\t}\n\t}()')
if 'budget-fast' in m:
    fn='func (b *byteBudget) acquire'
    patch(fn,'''stop := context.AfterFunc(ctx, func() {
		b.mu.Lock()
		b.cond.Broadcast()
		b.mu.Unlock()
	})
	defer stop()
	b.mu.Lock()
	defer b.mu.Unlock()''','''var stop func() bool
	b.mu.Lock()
	defer func() {
		b.mu.Unlock()
		if stop != nil {
			stop()
		}
	}()
	if b.avail < n {
		stop = context.AfterFunc(ctx, func() {
			b.mu.Lock()
			b.cond.Broadcast()
			b.mu.Unlock()
		})
	}''')
if 'frame-classes' in m or 'frame-dual' in m or 'frame-budgeted' in m:
    swap('func getBulkFrame(size int64) []byte {','''func bulkFrameClass(size int64) int64 {
	maxClass := int64(bulkFrameCap())
	if size > maxClass {
		return size
	}
	n := int64(64 << 10)
	for n < size {
		n <<= 1
	}
	return min(n, maxClass)
}

func getBulkFrame(size int64) []byte {''')
    patch('func getBulkFrame','''if n := len(bulkFrames.free); n > 0 {
		b, bulkFrames.free = bulkFrames.free[n-1], bulkFrames.free[:n-1]
	}
	bulkFrames.Unlock()
	if int64(cap(b)) < size {
		b = make([]byte, 0, max(int64(bulkFrameCap()), size))
	}''','''class := bulkFrameClass(size)
	// Reserve the smallest available class. A smaller transfer does not
	// consume a large idle frame; its byte budget is based on its own size.
	if class <= int64(bulkFrameCap()) {
		for i := len(bulkFrames.free) - 1; i >= 0; i-- {
			if int64(cap(bulkFrames.free[i])) == class {
				last := len(bulkFrames.free) - 1
				b = bulkFrames.free[i]
				bulkFrames.free[i] = bulkFrames.free[last]
				bulkFrames.free[last] = nil
				bulkFrames.free = bulkFrames.free[:last]
				break
			}
		}
	}
	bulkFrames.Unlock()
	if b == nil {
		b = make([]byte, 0, class)
	}''')
    patch('func putBulkFrame','if cap(b) != bulkFrameCap() {','if cap(b) > bulkFrameCap() || int64(cap(b)) != bulkFrameClass(int64(cap(b))) {')
if 'frame-dual' in m:
    patch('func bulkFrameClass', 'n := int64(64 << 10)\n\tfor n < size {\n\t\tn <<= 1\n\t}\n\treturn min(n, maxClass)','if size <= 256<<10 {\n\t\treturn min(256<<10, maxClass)\n\t}\n\treturn maxClass')
    patch('func getBulkFrame', 'for i := len(bulkFrames.free) - 1; i >= 0; i-- {\n\t\t\tif int64(cap(bulkFrames.free[i])) == class {\n\t\t\t\tlast := len(bulkFrames.free) - 1\n\t\t\t\tb = bulkFrames.free[i]\n\t\t\t\tbulkFrames.free[i] = bulkFrames.free[last]\n\t\t\t\tbulkFrames.free[last] = nil\n\t\t\t\tbulkFrames.free = bulkFrames.free[:last]\n\t\t\t\tbreak\n\t\t\t}\n\t\t}','idx := -1\n\t\tfor i := len(bulkFrames.free) - 1; i >= 0; i-- {\n\t\t\tc := int64(cap(bulkFrames.free[i]))\n\t\t\tif c == class {\n\t\t\t\tidx = i\n\t\t\t\tbreak\n\t\t\t}\n\t\t\tif c >= size && idx < 0 {\n\t\t\t\tidx = i\n\t\t\t}\n\t\t}\n\t\tif idx >= 0 {\n\t\t\tlast := len(bulkFrames.free) - 1\n\t\t\tb = bulkFrames.free[idx]\n\t\t\tbulkFrames.free[idx] = bulkFrames.free[last]\n\t\t\tbulkFrames.free[last] = nil\n\t\t\tbulkFrames.free = bulkFrames.free[:last]\n\t\t}')
    patch('func putBulkFrame', 'if len(bulkFrames.free) <= maxBulkWorkers {\n\t\tbulkFrames.free = append(bulkFrames.free, b)\n\t}','if len(bulkFrames.free) <= maxBulkWorkers {\n\t\tbulkFrames.free = append(bulkFrames.free, b)\n\t} else {\n\t\t// Keep the first idle buffer in a new class under the old slot\n\t\t// ceiling, rather than repeatedly allocating it in a mixed workload.\n\t\tanother := false\n\t\tfor _, q := range bulkFrames.free {\n\t\t\tanother = another || cap(q) == cap(b)\n\t\t}\n\t\tif !another {\n\t\t\tbulkFrames.free[0] = b\n\t\t}\n\t}')
if 'frame-budgeted' in m:
    patch('func bulkFrameClass', 'n := int64(64 << 10)\n\tfor n < size {\n\t\tn <<= 1\n\t}\n\treturn min(n, maxClass)','if size <= 256<<10 {\n\t\treturn min(256<<10, maxClass)\n\t}\n\treturn maxClass')
    patch('func putBulkFrame', 'if len(bulkFrames.free) <= maxBulkWorkers {\n\t\tbulkFrames.free = append(bulkFrames.free, b)\n\t}','var used int64\n\tlike := 0\n\tfor _, f := range bulkFrames.free {\n\t\tused += int64(cap(f))\n\t\tif cap(f) == cap(b) {\n\t\t\tlike++\n\t\t}\n\t}\n\t// Allow each of the two classes to warm, but never retain more\n\t// idle buffer bytes than the original large-frame-only free list.\n\tif like < maxBulkWorkers && used+int64(cap(b)) <= int64(maxBulkWorkers+1)*int64(bulkFrameCap()) {\n\t\tbulkFrames.free = append(bulkFrames.free, b)\n\t}')
Path(sys.argv[2]).write_text(s)
