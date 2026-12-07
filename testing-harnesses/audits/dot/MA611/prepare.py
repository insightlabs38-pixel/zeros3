import hashlib,pathlib,sys
s=pathlib.Path(sys.argv[1]).read_bytes()
assert hashlib.sha256(s).hexdigest()=='4f6eedd2894e25422020523b863e91024182d88e646538e6b590d76ccccb9131'
s=s.decode()
def change(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b)
change("""func (s *Store) loadManifestBytesV(id string, sha [32]byte, h *packHandles) ([]byte, bool, error) {
	var recErr error""","""func (s *Store) loadManifestBytesV(id string, sha [32]byte, h *packHandles) ([]byte, bool, error) {
	return s.loadManifestBytesScan611(id, sha, h, nil)
}

// A rotation read can borrow scratch only until the caller has finished
// parsing this manifest. The packed identity and fallback are unchanged.
func (s *Store) loadManifestBytesScan611(id string, sha [32]byte, h *packHandles, scratch *[]byte) ([]byte, bool, error) {
	var recErr error""")
change("""	data, err := os.ReadFile(filepath.Join(s.root, "manifests", id+".json"))
	if err != nil && recErr != nil {""","""	p := filepath.Join(s.root, "manifests", id+".json")
	var data []byte
	var err error
	if scratch == nil {
		data, err = os.ReadFile(p)
	} else {
		data, err = readManifestScan611(p, scratch)
	}
	if err != nil && recErr != nil {""")
start=s.index('// readManifestSHA is')
s=s[:start]+"""// readManifestScan611 obtains a fresh descriptor on each verification. Small
// loose manifests avoid a size query and borrow one worker-owned buffer. A
// large manifest keeps reading that exact descriptor, even if the path moves.
func readManifestScan611(path string, scratch *[]byte) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if *scratch == nil {
		*scratch = make([]byte, 4096)
	}
	b := *scratch
	used := 0
	for used < len(b) {
		n, err := f.Read(b[used:])
		used += n
		if err == io.EOF {
			return b[:used], nil
		}
		if err != nil {
			return b[:used], err
		}
	}
	return io.ReadAll(io.MultiReader(bytes.NewReader(b), f))
}

"""+s[start:]
change("""func (s *Store) analyzeManifest(uuid string, sha [32]byte, h *packHandles) *reachManifest {
	m := &reachManifest{}
	data, verified, rerr := s.loadManifestBytesV(uuid, sha, h)""","""func (s *Store) analyzeManifest(uuid string, sha [32]byte, h *packHandles) *reachManifest {
	return s.analyzeManifestScan611(uuid, sha, h, nil)
}

func (s *Store) analyzeManifestScan611(uuid string, sha [32]byte, h *packHandles, scratch *[]byte) *reachManifest {
	m := &reachManifest{}
	data, verified, rerr := s.loadManifestBytesScan611(uuid, sha, h, scratch)""")
change("""	parallelForState(len(aud), maintWorkers(), 64, func() *packHandles { return &packHandles{} }, (*packHandles).close,
		func(h *packHandles, k int) { aud[k].v = s.analyzeManifest(aud[k].id, aud[k].sha, h) })""","""	type auditWorker struct {
		pack packHandles
		buf  []byte
	}
	parallelForState(len(aud), maintWorkers(), 64, func() *auditWorker { return &auditWorker{} },
		func(w *auditWorker) { w.pack.close() },
		func(w *auditWorker, k int) { aud[k].v = s.analyzeManifestScan611(aud[k].id, aud[k].sha, &w.pack, &w.buf) })""")
pathlib.Path(sys.argv[2]).write_text(s)
