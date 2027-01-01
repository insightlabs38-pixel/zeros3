import pathlib,sys,difflib,hashlib
p=pathlib.Path(sys.argv[1]);b=p.read_bytes();assert hashlib.sha1(b'blob '+str(len(b)).encode()+b'\0'+b).hexdigest()=='6f5741f0d18cad7c1c7cc4a8ace186d51525c23b'
old=s=b.decode()
def rep(a,b):
 global s
 assert s.count(a)==1,(a[:120],s.count(a));s=s.replace(a,b)
def section(a,z,fn):
 global s
 i=s.index(a);j=s.index(z,i);x=s[i:j];y=fn(x);assert x!=y;s=s[:i]+y+s[j:]
def one(x,a,b):
 assert x.count(a)==1,(a[:100],x.count(a));return x.replace(a,b)
# Exact existing genRoot checked parser supplies timestamps, commitments and logical size for all types.
a='// genSelected lists the roots that rules select, by kind and ID, with their owners.'
rep(a,'''// RootGenerationInfo describes one checked immutable generation, in the same units as lifecycle planning.
type RootGenerationInfo struct {
	Generation uint64    `json:"generation"`
	Created    time.Time `json:"created_at"`
	Commitment string    `json:"commitment"`
	Bytes      int64     `json:"logical_bytes"`
}

// GenerationHistory lists checked retained generations, oldest first. The IDs are enumerated once;
// a generation retired before its root can be read fails the whole listing, rather than silently returning part.
func (s *Store) GenerationHistory(kind, id string) ([]RootGenerationInfo, error) {
	k := genKinds[kind]
	if k == nil {
		return nil, fmt.Errorf("%w: unknown generation kind %q", errVolumeArgument, kind)
	}
	if !validSnapshotUUID(id) {
		return nil, k.none
	}
	gens, err := s.rootGenerations(k, id)
	if err != nil {
		return nil, err
	}
	if len(gens) == 0 {
		return nil, k.none
	}
	out := make([]RootGenerationInfo, 0, len(gens))
	for _, g := range gens {
		created, commit, size, err := s.genRoot(k, id, g)
		if err != nil {
			return nil, err
		}
		out = append(out, RootGenerationInfo{g, created.UTC(), hex.EncodeToString(commit[:]), size})
	}
	return out, nil
}

'''+a)
rep('  list | show [-gen N] VOLUME | generations VOLUME','  list | show [-gen N] VOLUME | generations [-long] VOLUME')
section('func runVolume(args []string)', 'type volArgs struct',lambda x:one(one(x,'keep := f.Int("keep", 0, "generations to keep")','keep := f.Int("keep", 0, "generations to keep")\n\tlong := f.Bool("long", false, "generations: include creation times, commitments and logical bytes")'),'keep: *keep, minLive:', 'keep: *keep, long: *long, minLive:'))
rep('type volArgs struct {\n\tgen, base, expect uint64','type volArgs struct {\n\tlong              bool\n\tgen, base, expect uint64')
rep('''case "generations":
		gens, err := s.VolumeGenerations(arg)''','''case "generations":
		if a.long {
			rows, err := s.GenerationHistory("volume", arg)
			if err == nil {
				volPrint(rows)
			}
			return err
		}
		gens, err := s.VolumeGenerations(arg)''')
rep('''case "GET generations":
		q := query("volume")
		if q.err != nil {
			return nil, q.err
		}
		gens, err := s.VolumeGenerations(q.q.Get("volume"))''','''case "GET generations":
		q := query("volume", "long")
		long := q.flag("long")
		if q.err != nil {
			return nil, q.err
		}
		if long {
			rows, err := s.GenerationHistory("volume", q.q.Get("volume"))
			return map[string]any{"generations": rows}, err
		}
		gens, err := s.VolumeGenerations(q.q.Get("volume"))''')
rep('''case "generations":
		return get("generations", volValues("volume", arg))''','''case "generations":
		q := volValues("volume", arg)
		if a.long {
			q.Set("long", "1")
		}
		return get("generations", q)''')
rep('  list | show TREE | generations TREE','  list | show TREE | generations [-long] TREE')
rep('type treeArgs struct {\n\tgen, base, expect uint64','type treeArgs struct {\n\tlong              bool\n\tgen, base, expect uint64')
rep('f.IntVar(&a.keep, "keep", 0, "generations to keep")','f.IntVar(&a.keep, "keep", 0, "generations to keep")\n\tf.BoolVar(&a.long, "long", false, "generations: include creation times, commitments and logical bytes")')
rep('''case "generations":
		return show(s.FileTreeGenerations(id))''','''case "generations":
		if a.long {
			return show(s.GenerationHistory("tree", id))
		}
		return show(s.FileTreeGenerations(id))''')
rep('''case "GET generations":
		if err := query("tree"); err != nil {
			return nil, err
		}
		gens, err := s.FileTreeGenerations(tree)''','''case "GET generations":
		if err := query("tree", "long"); err != nil {
			return nil, err
		}
		long := q.flag("long")
		if q.err != nil {
			return nil, q.err
		}
		if long {
			rows, err := s.GenerationHistory("tree", tree)
			return map[string]any{"generations": rows}, err
		}
		gens, err := s.FileTreeGenerations(tree)''')
rep('''case "generations":
		var l struct {
			Generations []uint64 `json:"generations"`
		}
		q.Del("generation")
		if err := c.do(http.MethodGet, "generations", q, nil, &l); err != nil {''','''case "generations":
		var l struct {
			Generations json.RawMessage `json:"generations"`
		}
		q.Del("generation")
		if a.long {
			q.Set("long", "1")
		}
		if err := c.do(http.MethodGet, "generations", q, nil, &l); err != nil {''')
rep('  show ID [-gen N]                  a generation (0: the head) and the list of generations','  show ID [-gen N]                  a generation (0: the head) and the list of generations\n  generations [-long] ID            retained generations; long includes checked time, commitment and bytes')
section('func (s *Store) recordsOp(', 'func (srv *Server) handleRecords', lambda x:one(x,'case "GET show":','''case "GET generations":
		q := parseVolQuery(rawQuery, "id", "long")
		long := q.flag("long")
		if q.err != nil {
			return nil, q.err
		}
		id := q.q.Get("id")
		if long {
			return s.GenerationHistory("records", id)
		}
		return s.RecordsGenerations(id)
	case "GET show":'''))
section('func runRecords(args []string)', 'func recordsReadOps(',lambda x:one(one(one(x,'"show": 1, "put": 2','"show": 1, "generations": 1, "put": 2'),'gen := f.Uint64("gen", 0, "generation (0: the head)")','gen := f.Uint64("gen", 0, "generation (0: the head)")\n\tlong := f.Bool("long", false, "generations: include creation times, commitments and logical bytes")'),'case "show":\n\t\top = "GET show"','case "generations":\n\t\top = "GET generations"\n\t\tif *long {\n\t\t\tq.Set("long", "1")\n\t\t}\n\tcase "show":\n\t\top = "GET show"'))
rep('"GET " + zeros3RecordsPrefix + "show": true,','"GET " + zeros3RecordsPrefix + "show": true, "GET " + zeros3RecordsPrefix + "generations": true,')
# Avoid touching original layout except exact small edits; source is already gofmt and new lines are formatted.
print(''.join(difflib.unified_diff(old.splitlines(keepends=True),s.splitlines(keepends=True),'a/zeros3.go','b/zeros3.go')),end='')
