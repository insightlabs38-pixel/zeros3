#!/usr/bin/env python3
from pathlib import Path
import sys
p,out=map(Path,sys.argv[1:])
s=p.read_text()
def change(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
change('''	optional bool
}

const (
	packFixedBytes''','''	optional bool
	mergeOnly bool // added by the small merge, not by raw compression or reclamation
}

const (
	packFixedBytes''')
change('''			u.optional = true
			sel = append(sel, u)
			rep.SmallMerged++''','''			u.optional = true
			u.mergeOnly = true
			sel = append(sel, u)
			rep.SmallMerged++''')
change('''	if dest == nil && opt.Layout != layoutRecon && len(doomed) > 0 && !slices.ContainsFunc(doomed, func(u packUsage) bool { return !u.optional }) {''','''	// The ordinary caps may clip a small-merge run to one source. Such a
	// pass can stage and re-encode the same pack over and over. The
	// existing verified keep path is allowed to avoid the stage only
	// after proving the actual replacement bytes equal those on disk.
	if len(doomed) == 1 && doomed[0].mergeOnly && doomed[0].DeadRecords == 0 &&
		dest == nil && !opt.Placement && opt.Layout == layoutLocality &&
		doomed[0].v2 == s.packFormatV2() &&
		opt.Compress && opt.BlockLog == 0 && opt.MaxStageBytes == 0 {
		enc.keepUnchanged = true
	}
	if dest == nil && opt.Layout != layoutRecon && len(doomed) > 0 && !slices.ContainsFunc(doomed, func(u packUsage) bool { return !u.optional }) {''')
change('''		var rres RepackResult
		carry, err = s.carryLivePacks(doomed, live, dest, opt.TargetBytes, enc, &rres)''','''		var rres RepackResult
		if enc.keepUnchanged {
			rres.PacksRewritten = len(doomed)
		}
		carry, err = s.carryLivePacks(doomed, live, dest, opt.TargetBytes, enc, &rres)''')
change('''			if err == nil && info.id == u.ID {
				delete(skip, u.idx)
				res.PacksKeptUnchanged++''','''			if err == nil && info.id == u.ID {
				delete(skip, u.idx)
				if enc.isolate {
					s.retire.cancel(u.tier, u.ID)
				}
				res.PacksKeptUnchanged++''')
out.write_text(s)
