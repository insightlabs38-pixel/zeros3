from pathlib import Path
import sys
p,q=map(Path,sys.argv[1:])
s=p.read_text()
where=s.index('// buildDescriptorSyncPlan borrows')
extra='''// scanTypedLocalSyncPlan preserves the CDC identity and the earliest upload
// offset while building typed descriptors without an intermediate chunk roster.
func scanTypedLocalSyncPlan(path string, sizeHint int64) (syncPlan, error) {
	f, err := os.Open(path)
	if err != nil {
		return syncPlan{}, err
	}
	defer f.Close()
	c := newCDCChunker(f)
	defer c.release()
	hint := int(min(max(0, sizeHint)/cdcTargetChunkSize+1, 4096))
	p := syncPlan{ordered: make([]syncChunkDescriptor, 0, hint), offsetBySHA: make(map[string]int64, hint)}
	duplicate := false
	for {
		part, err := c.nextView()
		if err == io.EOF {
			break
		}
		if err != nil {
			return syncPlan{}, err
		}
		sum := sha256.Sum256(part)
		d := syncChunkDescriptor{SHA256: hex.EncodeToString(sum[:]), Length: int64(len(part))}
		if _, seen := p.offsetBySHA[d.SHA256]; seen {
			if !duplicate {
				p.unique = slices.Clone(p.ordered)
				duplicate = true
			}
		} else {
			p.offsetBySHA[d.SHA256] = p.logicalBytes
			if duplicate {
				p.unique = append(p.unique, d)
			}
		}
		p.ordered = append(p.ordered, d)
		p.logicalBytes += d.Length
	}
	// The plan consumers borrow both lists read-only.
	if !duplicate && len(p.ordered) != 0 {
		p.unique = p.ordered
	}
	return p, nil
}

'''
s=s[:where]+extra+s[where:]
old='''				chunks, total, err := scanLocalFileForSync(job.cfg.LocalPath)
				if err != nil {
					job.err, job.done = fmt.Errorf("sync: scanning local file: %w", err), true
					return
				}
				job.plan = buildSyncPlan(chunks, total)'''
new='''				var err error
				job.plan, err = scanTypedLocalSyncPlan(job.cfg.LocalPath, job.before.Size())
				if err != nil {
					job.err, job.done = fmt.Errorf("sync: scanning local file: %w", err), true
				}'''
assert s.count(old)==1
s=s.replace(old,new)
old='''		chunks := make([]syncChunkDescriptor, len(job.plan.ordered))
		for i, c := range job.plan.ordered {
			chunks[i] = syncChunkDescriptor{SHA256: c.SHA256, Length: c.Length}
		}
		commits = append'''
assert s.count(old)==1
s=s.replace(old,'''		chunks := job.plan.ordered
		commits = append''')
q.write_text(s)
