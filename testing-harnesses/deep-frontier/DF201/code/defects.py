#!/usr/bin/env python3
"""defects.py REPO WORK [N...] : plants one defect at a time in a copy of the engine and runs DF201's tests. A line per defect: the tests that notice."""
import os,re,shutil,subprocess,sys
R,W=sys.argv[1:3]; pick=set(map(int,sys.argv[3:]))
D=[
('a mend truncates an appended file','fi.Size() > v.size && !grows','fi.Size() > v.size'),
('sound records of a damaged file may be replaced','''	for _, x := range sound {
		if same, err := sameRange(f, v, x[0], x[1]); err != nil || !same {
			return false, err
		}
	}
''',''),
('a journal of another past is accepted','if same, err := sameRange(f, v, start, max(start, live.ValidEnd)); err != nil || !same {','if err := error(nil); err != nil {'),
('a sound file is judged by the generation','''	if why == nil {
		return nil // written since
	}''','''	if why == nil {
		why = errMendUnknown
	}'''),
('a candidate is written without its proof','why = mendJudge(e.path, v, v.size, need); why != nil && !errors.Is(why, errMendUnknown)','why = mendJudge(e.path, v, v.size, need); why != nil && false'),
('lost commits after the generation are not noticed','if w, err := readJournalWatermark(filepath.Join(m.root, "journal", journalWatermarkName)); err != nil || w.Store != storeTag(m.src.g.StoreID) {\n			return unrepaired','if err := errProtTable; err == nil {\n			return unrepaired'),
('FORMAT.json before its copy','''	if protExists(filepath.Join(root, protLocalDir)) {
		if err := writeFormatTwin(root, data); err != nil {
			return err
		}
	}
	fireTestHook(hookFormatTwin)''','''	fireTestHook(hookFormatTwin)
	defer writeFormatTwin(root, data)'''),
('a segment is cut before it is mended','&& mendSegment(s.root, de.Name()) {','&& false {'),
('a damaged file enters a generation','		if why != nil {\n			return fmt.Errorf("%w: %s: %v", errProtMetaDamaged, rel, why)','		if false {\n			return fmt.Errorf("%w: %s: %v", errProtMetaDamaged, rel, why)'),
('gone roots come back unasked','		m.rep.list(&m.rep.Absent, e.path)\n		put = m.opt.missing\n	case volumesDir','		m.rep.list(&m.rep.Absent, e.path)\n		put = true\n	case volumesDir'),
('roots without their content stay put back','	for _, rel := range slices.Backward(slices.Clone(rep.Mend.put)) {','	for _, rel := range []string{} {'),
('another store\'s generation is used','f.StoreID != m.src.g.StoreID {','false {'),
('history sealed later has no way back','	if m.opt.live != nil || f == nil || size < e.size {\n		return false, nil','	if true || m.opt.live != nil || f == nil || size < e.size {\n		return false, nil'),
('segment names start from 1 again','nextSeq: segFirstSeq()}','nextSeq: 1}'),
('a numbered segment needs no unit to be known','			if hi <= size && !slices.ContainsFunc(v.patch, func(p mendPatch) bool { return p.off < hi && lo < p.off+p.n }) {','			if hi <= size {'),
('a recovered file is not proven as a whole','if hex.EncodeToString(h.Sum(nil)) != r.id {','if false {'),
('pieces of two files are mixed','r.g != m.g || r.id != id || !slices.Equal(cols, m.cols)','r.g != m.g'),
('a damaged archive is protected','return st, fmt.Errorf("archive: not protected, because it does not verify: %w", err)','st.Archive = ""'),
('the healer never looks at metadata','		if !at.After(now) {\n			h.mend()','		if false {\n			h.mend()'),
]
src=open(R+'/zeros3.go').read()
if not os.path.exists(W): subprocess.run(['git','-C',R,'worktree','add','--detach','-f',W],check=True,capture_output=True)
for f in os.listdir(R):
    if f.endswith('.go'): shutil.copy(f'{R}/{f}',W)
for i,(what,a,b) in enumerate(D,1):
    if pick and i not in pick: continue
    if src.count(a)!=1: print(i,what,'NOT PLANTED',src.count(a),flush=True); continue
    open(W+'/zeros3.go','w').write(src.replace(a,b))
    c=subprocess.run(['go','test','-run','^TestDF201','.'],cwd=W,capture_output=True,text=True); o=c.stdout+c.stderr
    t=sorted(set(re.findall(r'--- FAIL: (\w+)',o))); print(i,what+':','caught by '+', '.join(t) if t else ('BUILD '+o[-300:] if 'build failed' in o or 'vet:' in o else 'crash' if c.returncode else 'NOT NOTICED'),flush=True)
