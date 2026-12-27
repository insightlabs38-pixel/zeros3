from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
h='''// lockRecall cooperates with runs and explicit checks from this build.
// A job's counted slices must not be rewritten while another run appends them.
func lockRecall(dir string) (*os.File, error) {
	f, err := os.OpenFile(filepath.Join(dir, "recall.lock"), os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		return nil, fmt.Errorf("archive: recall %s is busy: %w", dir, err)
	}
	return f, nil
}

type RecallCheckStatus struct {
	Job string \x60json:"job"\x60
	Set string \x60json:"set"\x60
	Status string \x60json:"status"\x60
	ComparedMedia bool \x60json:"compared_media"\x60
	Checked int \x60json:"slices_checked"\x60
	Bytes int64 \x60json:"bytes_read"\x60
	Unmarked int \x60json:"slices_unmarked"\x60
}

// checkRecall checks only counted slices, against the recorded digests. If
// original media are supplied, the digest directory is also compared with
// their independently verified column commitments before modifying markers.
func checkRecall(dir string, media []string) (st RecallCheckStatus, err error) {
	st.Job = dir
	if !isRecallJob(dir) {
		return st, fmt.Errorf("archive: %s is not a recall job", dir)
	}
	lock, err := lockRecall(dir)
	if err != nil { return st, err }
	defer lock.Close()
	var job RecallJob
	b, err := os.ReadFile(filepath.Join(dir, recallFile))
	if err == nil { err = json.Unmarshal(b, &job) }
	if err != nil || job.Format != recallFormat || job.Version != 1 {
		return st, fmt.Errorf("archive: %s: damaged recall plan: %v", dir, err)
	}
	m, err := openRecallSet(dir)
	if err != nil { return st, err }
	defer m.Close()
	st.Set = job.Set
	g := m.g
	if job.Set != m.info.Set || job.Archive != m.info.Archive || len(job.Need) != g.k+g.m {
		return st, errors.New("archive: recall plan and staged set disagree")
	}
	for j, list := range job.Need {
		for _, x := range list {
			if x < 0 || x >= g.slices(j) { return st, errors.New("archive: invalid recall slice") }
		}
	}
	for _, j := range job.Lost {
		if j < 0 || j >= g.k+g.m { return st, errors.New("archive: invalid lost medium") }
	}
	if len(job.Lost) > g.m { return st, errors.New("archive: invalid recall loss count") }
	var want int64
	for j := range g.k+g.m { want += int64(g.slices(j))*32 }
	fi, err := os.Stat(filepath.Join(dir,"slices.bin"))
	if err != nil { return st, err }
	if fi.Size() != want { return st, errors.New("archive: invalid recall slice directory length") }
	if len(media) != 0 {
		sets, rest, err := openMedia(media)
		for _, x := range sets { defer x.Close() }
		if err != nil { return st, err }
		if len(rest)!=0 || len(sets)!=1 || sets[0].info.Set!=job.Set || sets[0].info.Archive!=job.Archive || sets[0].g!=g || sets[0].info.BootstrapSHA!=m.info.BootstrapSHA {
			return st, errors.New("archive: supplied media disagree with recall set")
		}
		for j := range m.sums { if !slices.Equal(m.sums[j],sets[0].sums[j]) { return st, errors.New("archive: recall and medium slice digests disagree") } }
		st.ComparedMedia = true
	}
	// Gather proposed marker changes before writing any, so an I/O error
	// other than a short/missing or digest-mismatched slice does not unmark
	// an otherwise valid column. Atomic per-column replacement is restartable.
	updates := make([][]byte,g.k+g.m)
	changed := make([]bool,g.k+g.m)
	buf := make([]byte,g.slice)
	for j := range g.k+g.m {
		done, err := readRecallDone(dir,j,g.slices(j))
		if err != nil { return st, err }
		for x, set := range done {
			if !set { continue }
			st.Checked++
			lo,hi := g.span(j,x)
			p := buf[:hi-lo]
			good := false
			if len(m.src[j]) != 0 {
				n, e := m.src[j][0].f.ReadAt(p,lo)
				st.Bytes += int64(n)
				if e != nil && !errors.Is(e,io.EOF) { return st,e }
				good = n==len(p) && sha256.Sum256(p)==m.sums[j][x]
			}
			if good { updates[j]=binary.LittleEndian.AppendUint32(updates[j],uint32(x)) } else { changed[j]=true;st.Unmarked++ }
		}
	}
	for j, change := range changed {
		if change {
			if err := writeFileSync(recallPath(dir,"done",j),updates[j]); err != nil { return st,err }
		}
	}
	st.Status="checked"
	return st,nil
}

'''.replace('\\x60','`')
# The Python escape sequences above are actual backticks after parsing.
anchor='// runRecall plans a recall (the first run, or -plan) and stages what the media given now hold of it.'
assert anchor in s;s=s.replace(anchor,h+anchor,1)
a='''	exists := dir != "" && isRecallJob(dir)
	if exists {'''
b='''	exists := dir != "" && isRecallJob(dir)
	if exists && !planOnly {
		lock, err := lockRecall(dir)
		if err != nil { return st, err }
		defer lock.Close()
	}
	if exists {'''
assert a in s;s=s.replace(a,b,1)
a='''		if err := os.MkdirAll(dir, 0o755); err != nil {
			return st, err
		}
		boot := make([]byte, 0)'''
b='''		if err := os.MkdirAll(dir, 0o755); err != nil {
			return st, err
		}
		lock, err := lockRecall(dir)
		if err != nil { return st, err }
		defer lock.Close()
		if isRecallJob(dir) { return st, errors.New("archive: recall was created by another run; retry with media only") }
		boot := make([]byte, 0)'''
assert a in s;s=s.replace(a,b,1)
a='''		plan := f.Bool("plan", false, "")
		geometry := f.String("geometry", "tape", "")'''
b='''		plan := f.Bool("plan", false, "")
		check := f.Bool("check", false, "")
		geometry := f.String("geometry", "tape", "")'''
assert a in s;s=s.replace(a,b,1)
a='''		f.Parse(args[1:])
		geo, err := parseMediaGeometry(*geometry)
		if err != nil || (*job == "") != *plan {'''
b='''		f.Parse(args[1:])
		if *check {
			if *plan || *job == "" || len(roots)+len(whole)+len(lost) != 0 { usage() }
			st, err := checkRecall(*job,f.Args())
			fail(err)
			volPrint(st)
			return
		}
		geo, err := parseMediaGeometry(*geometry)
		if err != nil || (*job == "") != *plan {'''
assert a in s;s=s.replace(a,b,1)
s=s.replace('  list|cat|extract       as zeros3 bundle list|cat|extract, on archives and bundles together','  recall -job DIR -check [MEDIUM...]   verify counted staged slices and unmark those lost or damaged; optional media\n         independently prove the recorded slice digests; run ordinary recall again to re-stage.\n  list|cat|extract       as zeros3 bundle list|cat|extract, on archives and bundles together',1)
Path(sys.argv[2]).write_text(s)
# Use owner's gofmt on PATH; exact current source remains unchanged outside these six hunks.
import subprocess
subprocess.run(["gofmt","-w",sys.argv[2]],check=True)
