from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a='''	Unmapped int64       `json:"unmapped"` // bytes of the head's chunks that the head does not read, before
}'''
b='''	Unmapped int64       `json:"unmapped"` // bytes of the head's chunks that the head does not read, before
	RecoveredWorkingState bool `json:"recovered_working_state,omitempty"` // flushed edits after the recovered committed head
	PublishedRecovered bool `json:"published_recovered,omitempty"` // those edits were published by this compaction
}'''
assert s.count(a)==1;s=s.replace(a,b)
a='''	res.Root = w.Head()
	bs := res.Root.Block
	type use struct'''
b='''	res.Root = w.Head()
	// Opening a native writer can recover acknowledged edits into its
	// working state. Distinguish them from physical compaction of the
	// recovered committed head; an old note may describe different data.
	res.RecoveredWorkingState=w.size!=res.Root.Size||len(w.dirty)>0||len(w.pend)>0||w.folded||!slices.Equal(w.refs,res.Root.runs)||w.view.tree.ref!=res.Root.tree
	bs := res.Root.Block
	type use struct'''
assert s.count(a)==1;s=s.replace(a,b)
a='''	res.Root, err = w.Commit()
	return res, err
}

// VolumeExportRaw'''
b='''	before:=res.Root
	// Pure representation compaction preserves explicit logical metadata,
	// while publishing recovered logical edits keeps ordinary Commit's
	// existing note semantics.
	if !res.RecoveredWorkingState&&len(before.Note)>0 {res.Root,err=w.CommitNote(before.Note)} else {res.Root,err=w.Commit()}
	res.PublishedRecovered=err==nil&&res.RecoveredWorkingState&&res.Root.Gen>before.Gen
	return res, err
}

// VolumeExportRaw'''
assert s.count(a)==1;s=s.replace(a,b)
Path(sys.argv[2]).write_text(s)
