from pathlib import Path
import difflib
d=Path(__file__).parent
p=Path('/tmp/zs-base219/zeros3.go')
a=p.read_text();s=a
def rep(old,new):
 global s
 assert s.count(old)==1,(s.count(old),old[:180])
 s=s.replace(old,new,1)
rep('captureAPI     = 4 // 1:', 'captureAPI     = 5 // 5: explicit historical experiment members; 1:')
rep('Parent string           `json:"parent,omitempty"` // SERIES@N, a capsule this one needs: kept as long as this one is\n}', '''Parent string           `json:"parent,omitempty"` // SERIES@N, a capsule this one needs: kept as long as this one is
	Fixed map[string]uint64 `json:"fixed,omitempty"` // this request only: named existing tree generations
}''')
rep('if req.Of != "" {\n\t\treturn s.captureKeep(&req,', '''if req.Experiment != nil && len(req.Experiment.Fixed) != 0 && (req.Of != "" || req.Revert != nil || req.Fork != nil || req.Apply != nil) {
		return nil, expErr("fixed generations are for an ordinary experiment take")
	}
	if req.Of != "" {
		return s.captureKeep(&req,''')
rep('''	c, err := s.captureCut(rec.Members, false)
	if err != nil {
		return nil, err
	}
	defer c.release()
	if err := c.settle(); err != nil {''','''	// An explicit immutable generation is not part of the current-head
	// cut. Keep it independently until the capsule itself has published.
	// The remaining members retain the ordinary same-instant semantics.
	var fixed map[int]*FileTreeReader
	live := rec.Members
	var liveIndex []int
	if req.Experiment != nil && len(req.Experiment.Fixed) != 0 {
		fixed = make(map[int]*FileTreeReader, len(req.Experiment.Fixed))
		defer func() { for _, rd := range fixed { rd.Close() } }()
		live = make([]CaptureMember, 0, len(rec.Members))
		liveIndex = make([]int, len(rec.Members))
		for name, gen := range req.Experiment.Fixed {
			i := slices.IndexFunc(rec.Members, func(m CaptureMember) bool { return m.Name == name })
			if i < 0 || gen == 0 || rec.Members[i].Kind != "tree" {
				return nil, expErr("fixed member %q needs an existing nonzero tree generation", name)
			}
		}
		for i, m := range rec.Members {
			if gen, ok := req.Experiment.Fixed[m.Name]; ok {
				rd, e := s.FileTreeOpenReader(m.ID, gen)
				if e != nil { return nil, fmt.Errorf("fixed member %s: %w", m.Name, e) }
				fixed[i] = rd
			} else {
				liveIndex[i] = len(live)
				live = append(live, m)
			}
		}
	}
	c, err := s.captureCut(live, false)
	if err != nil {
		return nil, err
	}
	defer c.release()
	if err := c.settle(); err != nil {''')
start=s.index('func (s *Store) CaptureTake('); end=s.index('func (c *CaptureRecord) write(',start); whole=s; s=s[start:end]
rep('''		if m.Kind == "snapshot" {
			if err := s.captureSnapshot(m, c, i); err != nil {''','''		if rd := fixed[i]; rd != nil {
			r := rd.root
			m.Generation, m.Commitment = r.Gen, hex.EncodeToString(r.commit[:])
			m.Files, m.Bytes = r.Counts.Files, r.Counts.Bytes
			// It was explicitly selected, not made by this capture.
		} else if m.Kind == "snapshot" {
			at := i
			if liveIndex != nil { at = liveIndex[i] }
			if err := s.captureSnapshot(m, c, at); err != nil {''')
s=whole[:start]+s+whole[end:]
rep('''case d.Capture < 4 && x.Experiment != nil:
		return errors.New("the server does not know experiments")
	}''','''case d.Capture < 4 && x.Experiment != nil:
		return errors.New("the server does not know experiments")
	case d.Capture < 5 && x.Experiment != nil && len(x.Experiment.Fixed) != 0:
		return errors.New("the server does not support explicit historical experiment generations")
	}''')
rep('''		if err == nil && (req.Fork != nil || req.Apply != nil) {
			limit := int(min(q.num("limit", false), captureMaxListed))''','''		if err == nil && req.Experiment != nil && len(req.Experiment.Fixed) != 0 && (req.Fork != nil || req.Apply != nil || req.Revert != nil || req.Of != "") {
			err = expErr("fixed generations are for an ordinary experiment take")
		}
		if err == nil && (req.Fork != nil || req.Apply != nil) {
			limit := int(min(q.num("limit", false), captureMaxListed))''')
rep('MEMBER=tree:UUID...   a new series; prints it','MEMBER=tree:UUID[@N]...   a new series; prints it')
rep('take [-parent SERIES@N] SERIES   the same members at a new instant, with the same roles','take [-parent SERIES@N] [-at MEMBER=N]... SERIES   same members/roles; unqualified members at a new instant')
rep('''// parseExpRole reads MEMBER=ROLE[,order=PATH][,seed=N].''','''// expFixed selects an immutable member for this request, without
// changing the plan of future head-based captures.
func expFixed(req *ExperimentRequest, name string, gen uint64) error {
	if name == "" || gen == 0 || req.Fixed[name] != 0 { return expErr("invalid or repeated fixed generation for %q", name) }
	if req.Fixed == nil { req.Fixed = map[string]uint64{} }
	req.Fixed[name] = gen
	return nil
}

func expMember(x string, req *ExperimentRequest) (CaptureMember, error) {
	m, err := parseCaptureMember(x)
	if err != nil || m.Kind != "tree" || !strings.Contains(m.ID, "@") { return m, err }
	id, g, err := captureArg(m.ID)
	if err != nil { return m, err }
	m.ID = id
	return m, expFixed(req, m.Name, g)
}

// parseExpRole reads MEMBER=ROLE[,order=PATH][,seed=N].''')
rep('''	var from, base, roles stringsFlag
	f.Var(&from, "from", "")''','''	var from, base, roles, at stringsFlag
	f.Var(&at, "at", "explicit member generation for this capture, MEMBER=N")
	f.Var(&from, "from", "")''')
rep('''			req := CaptureRequest{Version: captureVersion, Series: series, Operation: newUUIDv7(), Name: *name, Declared: *declared, Experiment: &ExperimentRequest{Parent: *parent}}
			if cmd == "create" {''','''			req := CaptureRequest{Version: captureVersion, Series: series, Operation: newUUIDv7(), Name: *name, Declared: *declared, Experiment: &ExperimentRequest{Parent: *parent}}
			for _, a := range at {
				member, g, ok := strings.Cut(a, "=")
				n, err := strconv.ParseUint(g, 10, 64)
				if !ok || err != nil { return nil, expErr("want -at MEMBER=N") }
				if err := expFixed(req.Experiment, member, n); err != nil { return nil, err }
			}
			if cmd == "create" {''')
# Replace CLI parser only in runExperiment.
i=s.index('func runExperiment('); aa=s[:i]; ss=s[i:]
old='m, err := parseCaptureMember(a)'
assert ss.count(old)==1
s=aa+ss.replace(old,'m, err := expMember(a, req.Experiment)',1)
# Disallow silently ignored option on other commands.
rep('''		reads := cmd == "show" || cmd == "diff" || cmd == "samples" || cmd == "restore"
		if archiveSources''','''		if len(at) != 0 && cmd != "create" && cmd != "take" { return nil, expErr("-at applies to create or take") }
		reads := cmd == "show" || cmd == "diff" || cmd == "samples" || cmd == "restore"
		if archiveSources''')
import subprocess,tempfile
with tempfile.TemporaryDirectory() as td:
 q=Path(td)/"zeros3.go";q.write_text(s)
 subprocess.run(["gofmt","-w",str(q)],check=True)
 r=subprocess.run(["diff","-u","--label","a/zeros3.go","--label","b/zeros3.go",str(p),str(q)],capture_output=True)
 assert r.returncode==1
 (d/"native.patch").write_bytes(r.stdout)
