from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
modes=set(sys.argv[3].split(','))
def swap(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)
def fpatch(fn,a,b):
    global s
    i=s.index(fn); j=s.find('\nfunc ',i+1)
    if j<0: j=len(s)
    t=s[i:j]
    assert t.count(a)==1,(a,t.count(a))
    s=s[:i]+t.replace(a,b)+s[j:]
if 'root-filter' in modes:
    fn='func (s *Store) computeChunkRootMembership'
    swap('func (s *Store) computeChunkRootMembership() (','func (s *Store) computeChunkRootMembership(wanted map[string]bool) (')
    fpatch(fn,'add := func(root rootRef, sha string) {','''add := func(root rootRef, sha string) {
		if !wanted[sha] {
			return
		}''')
    fn='func (srv *Server) handleReachabilityQuery'
    fpatch(fn,'membership, err := srv.store.computeChunkRootMembership()','''wanted := make(map[string]bool, len(man.Chunks))
	for _, c := range man.Chunks {
		wanted[c.SHA256] = true
	}
	membership, err := srv.store.computeChunkRootMembership(wanted)''')
    fpatch(fn,'seen := make(map[string]bool, len(man.Chunks))','// Clear each target on first emission to retain manifest order.')
    fpatch(fn,'if seen[c.SHA256] {','if !wanted[c.SHA256] {')
    fpatch(fn,'seen[c.SHA256] = true','delete(wanted, c.SHA256)')
if 'root-compact' in modes:
    fn='func (s *Store) computeChunkRootMembership'
    swap('map[string]map[rootRef]bool, error','map[string]chunkRootMembership, error')
    fpatch(fn,'membership := map[string]map[rootRef]bool{}','membership := map[string]chunkRootMembership{}')
    fpatch(fn,'''m, ok := membership[sha]
		if !ok {
			m = map[rootRef]bool{}
			membership[sha] = m
		}
		m[root] = true''','''m := membership[sha]
		switch {
		case m.first.kind == "":
			m.first = root
			membership[sha] = m
		case m.first == root:
			// The first occurrence is already represented inline.
		case m.more != nil:
			m.more[root] = true
		default:
			m.more = map[rootRef]bool{root: true}
			membership[sha] = m
		}''')
    swap('type chunkReachabilityInfo struct {','''// chunkRootMembership keeps the common one-root case inline.
type chunkRootMembership struct {
	first rootRef
	more  map[rootRef]bool
}

func (m chunkRootMembership) reach(current rootRef) (count int, elsewhere bool) {
	if m.first.kind == "" {
		return 0, false
	}
	return 1 + len(m.more), m.first != current || len(m.more) > 0
}

type chunkReachabilityInfo struct {''')
    fn='func (srv *Server) handleReachabilityQuery'
    fpatch(fn,'''roots := membership[c.SHA256]
		elsewhere := false
		for root := range roots {
			if root != currentRoot {
				elsewhere = true
				break
			}
		}''','''count, elsewhere := membership[c.SHA256].reach(currentRoot)''')
    fpatch(fn,'RootCount: len(roots),','RootCount: count,')
if 'scan-view' in modes:
    fn='func scanLocalFileForSync'
    fpatch(fn,'c := newCDCChunker(f)','c := newCDCChunker(f)\n\tdefer c.release()')
    fpatch(fn,'chunk, err := c.next()','chunk, err := c.nextView()')
if 'worker-serial' in modes:
    fn='func runTransferWorkers'
    fpatch(fn,'sem := make(chan struct{}, workers)','''if workers == 1 {
		for i, item := range items {
			err := runCtx.Err()
			if err == nil {
				err = item.Do(runCtx)
				if err != nil && cancelOnError {
					cancel()
				}
			}
			results[i] = transferOutcome{SHA256: item.SHA256, Length: item.Length, Err: err}
		}
		return results
	}
	sem := make(chan struct{}, workers)''')
if 'peer-cap' in modes:
    fn='func readPeerBody'
    fpatch(fn,'data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))','''var data []byte
	var err error
	reader := io.LimitReader(resp.Body, limit+1)
	if hint := resp.ContentLength; hint >= 4096 && hint <= 256<<10 {
		var buf bytes.Buffer
		// Reserve a bounded hint plus ReadFrom's small EOF probe. Keep
		// the same independent byte limit and propagate real read errors.
		buf.Grow(int(hint) + 512)
		_, err = buf.ReadFrom(reader)
		data = buf.Bytes()
	} else {
		data, err = io.ReadAll(reader)
	}''')
if 'peer-guard' in modes:
    fn='func readPeerBody'
    fpatch(fn,'data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))','r := io.LimitReader(resp.Body, limit+1)\n\tvar data []byte\n\tvar err error\n\tif resp.ContentLength >= 4096 && resp.ContentLength <= 256<<10 {\n\t\t// A length header alone cannot reserve the large buffer. Require\n\t\t// actual progress first and preserve genuine reader errors.\n\t\tvar first [4096]byte\n\t\tn, e := r.Read(first[:])\n\t\tswitch {\n\t\tcase e == io.EOF:\n\t\t\tdata = bytes.Clone(first[:n])\n\t\tcase e != nil:\n\t\t\terr = e\n\t\tcase n < len(first):\n\t\t\tdata, err = io.ReadAll(io.MultiReader(bytes.NewReader(first[:n]), r))\n\t\tdefault:\n\t\t\tvar out bytes.Buffer\n\t\t\tout.Grow(int(resp.ContentLength) + 512)\n\t\t\tout.Write(first[:n])\n\t\t\t_, err = out.ReadFrom(r)\n\t\t\tdata = out.Bytes()\n\t\t}\n\t} else {\n\t\tdata, err = io.ReadAll(r)\n\t}')
if 'peer-progress' in modes or 'peer-small' in modes:
    fn='func readPeerBody'
    fpatch(fn,'data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))','r := io.LimitReader(resp.Body, limit+1)\n\tvar data []byte\n\tvar err error\n\tif resp.ContentLength >= 4096 && resp.ContentLength <= 256<<10 {\n\t\t// Hint a reservation only after at least a quarter of the advertised\n\t\t// body has actually arrived. The independent read limit remains.\n\t\tvar block [4096]byte\n\t\thint := int(resp.ContentLength)\n\t\tfor {\n\t\t\tn, e := r.Read(block[:])\n\t\t\tif n != 0 {\n\t\t\t\twant := len(data) + n\n\t\t\t\tif want > cap(data) && hint >= want && (hint+3)/4 <= want {\n\t\t\t\t\tnext := make([]byte, len(data), hint)\n\t\t\t\t\tcopy(next, data)\n\t\t\t\t\tdata = next\n\t\t\t\t}\n\t\t\t\tdata = append(data, block[:n]...)\n\t\t\t}\n\t\t\tif e != nil {\n\t\t\t\tif e != io.EOF {\n\t\t\t\t\terr = e\n\t\t\t\t}\n\t\t\t\tbreak\n\t\t\t}\n\t\t}\n\t\tif data == nil {\n\t\t\tdata = []byte{}\n\t\t}\n\t} else {\n\t\tdata, err = io.ReadAll(r)\n\t}')
if 'peer-small' in modes:
    fn='func readPeerBody'
    fpatch(fn,'var block [4096]byte','var probe [512]byte\n\t\tblock := probe[:]')
    fpatch(fn,'r.Read(block[:])','r.Read(block)')
    fpatch(fn,'\n\t\t}\n\t\tif data == nil {','\n\t\t\tif len(data) >= len(probe) && len(block) == len(probe) {\n\t\t\t\tblock = make([]byte, 4096)\n\t\t\t}\n\t\t}\n\t\tif data == nil {')
if 'snapshot-uuid' in modes:
    fn='func newSnapshotIndex'
    fpatch(fn,'for i, e := range d.Entries {','''var manifestIDs strings.Builder
	maxIDBytes := 0
	for _, e := range d.Entries {
		maxIDBytes += len(e.ManifestUUID)
	}
	manifestIDs.Grow(maxIDBytes)
	for i, e := range d.Entries {''')
    fpatch(fn,'ix.keys[i], ix.mans[i], ix.sums[i] = e.Key, e.ManifestUUID, sum','''start := manifestIDs.Len()
		manifestIDs.WriteString(e.ManifestUUID)
		ix.keys[i], ix.mans[i], ix.sums[i] = e.Key, manifestIDs.String()[start:], sum''')
if 'neg-digest' in modes:
    fn='func normalizedSyncDigest'
    swap('func normalizedSyncDigest(hexDigest string, length int64) ([32]byte, string, error) {','''func normalizedSyncDigest(hexDigest string, length int64) ([32]byte, string, error) {
	sum, err := validatedSyncDigest(hexDigest, length)
	if err != nil {
		return sum, "", err
	}
	return sum, hex.EncodeToString(sum[:]), nil
}

func validatedSyncDigest(hexDigest string, length int64) ([32]byte, error) {''')
    fn='func validatedSyncDigest'
    fpatch(fn,'return sum, "", fmt.Errorf("invalid chunk digest:', 'return sum, fmt.Errorf("invalid chunk digest:')
    fpatch(fn,'return sum, "", fmt.Errorf("invalid chunk length', 'return sum, fmt.Errorf("invalid chunk length')
    fpatch(fn,'return sum, hex.EncodeToString(sum[:]), nil','return sum, nil')
    fn='func (srv *Server) handleSyncNegotiate'
    fpatch(fn,'seen := make(map[string]bool, len(req.Chunks))','seen := make(map[[32]byte]bool, len(req.Chunks))')
    fpatch(fn,'sum, norm, err := normalizedSyncDigest(d.SHA256, d.Length)','sum, err := validatedSyncDigest(d.SHA256, d.Length)')
    fpatch(fn,'if seen[norm] {','if seen[sum] {')
    fpatch(fn,'seen[norm] = true','seen[sum] = true')
    fpatch(fn,'missing = append(missing, norm)','missing = append(missing, hex.EncodeToString(sum[:]))')
Path(sys.argv[2]).write_text(s)
