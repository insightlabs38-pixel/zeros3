from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
key="// syncDirectoryWindows runs three stages"
assert s.count(key)==1
helper='''// nextDirSyncWindow charges ordinary files before admitting them.
// A file above the window limit takes the existing per-file path by
// itself, so it cannot force a larger group-commit envelope.
func nextDirSyncWindow(jobs []dirSyncJob, start, width int, limit int64) (*dirSyncWindow, int) {
	w := &dirSyncWindow{}
	var charged int64
	for start < len(jobs) && len(w.jobs) < width {
		job := &jobs[start]
		before, err := os.Stat(job.cfg.LocalPath)
		if err != nil {
			job.err, job.done = fmt.Errorf("sync: %w", err), true
			w.jobs = append(w.jobs, job)
			start++
			continue
		}
		size := before.Size()
		solo := size > dirSyncSoloBytes || size > limit
		if len(w.jobs) != 0 && (solo || size > limit-charged) {
			break
		}
		job.before, job.solo = before, solo
		w.jobs = append(w.jobs, job)
		start++
		if solo {
			break
		}
		charged += size
	}
	return w, start
}

'''
s=s.replace(key,helper+key)
a=s.index("func syncDirectoryWindows(")
i=s.index("\t\t\tw := &dirSyncWindow{}",a)
j=s.index("\n\t\t\tparallelFor(len(w.jobs)",i)
s=s[:i]+'''			w, next := nextDirSyncWindow(jobs, start, width, dirSyncWindowBytes)
			start = next'''+s[j:]
Path(sys.argv[2]).write_text(s)
