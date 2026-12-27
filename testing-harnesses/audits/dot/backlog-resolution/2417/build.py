from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def rep(a,b):
 global s
 assert s.count(a)==1,repr(a)
 s=s.replace(a,b,1)
rep('''	SegmentRows string `json:"segment_rows,omitempty"`''','''	SegmentRows string `json:"segment_rows,omitempty"`
    JournalRows string `json:"journal_rows,omitempty"` // explicit local sealed-journal row parity: not loss of the file''')
rep('''	if c.SegmentRows != "" && (c.SegmentRows != protSegmentParity || !c.local()) {
		return errors.New("protect: segment_rows is \\"parity\\", and only beside the store")
	}''','''	if c.SegmentRows != "" && (c.SegmentRows != protSegmentParity || !c.local()) {
		return errors.New("protect: segment_rows is \\"parity\\", and only beside the store")
	}
    if c.JournalRows!="" && (c.JournalRows!=protSegmentParity || !c.local() || c.M<1) {
        return errors.New("protect: journal_rows parity requires local protection with at least one parity column")
    }''')
rep('''	SegmentCopies bool
}''','''	SegmentCopies bool
    JournalParity bool // explicit piece-damage protection of immutable sealed journals, not loss of a file
}''')
rep('''func protectInit(root string, o protInitOptions) error {
	if _, err := os.Stat(filepath.Join(root, "FORMAT.json")); err != nil {''','''func protectInit(root string, o protInitOptions) error {
    if o.JournalParity && (len(o.Domains)>0 || o.M==0) {return errors.New("protect: journal parity requires local protection with at least one parity column")}
	if _, err := os.Stat(filepath.Join(root, "FORMAT.json")); err != nil {''')
rep('''	if !o.SegmentCopies && len(o.Domains) == 0 {
		c.SegmentRows = protSegmentParity
	}''','''	if !o.SegmentCopies && len(o.Domains) == 0 {
		c.SegmentRows = protSegmentParity
	}
    if o.JournalParity {c.JournalRows=protSegmentParity}''')
i=s.index('func (c *protCapture) open(');j=s.index('\n}\n',i)+2;f=s[i:j]
a='''	e := protStatEnt(rel, fi)
	if o := c.old[rel]; o != nil && o.kind == protEntFile && o.ctime != 0 && o.ctime == e.ctime && o.ino == e.ino &&
		o.size == e.size && o.mtime == e.mtime && c.reusable(o.rows) {
		e.rows = o.rows
		c.ents = append(c.ents, e)
		return nil
	}'''
b='''	e := protStatEnt(rel, fi)
    until:=int64(0)
    sealed:=strings.HasPrefix(rel,"journal/"+journalHistoryDir+"/") && strings.Count(rel,"/")==2
    if sealed && c.cfg.local() && c.cfg.M>0 && c.cfg.JournalRows==protSegmentParity {
        until=e.size/(protRowK*protMetaPiece)*(protRowK*protMetaPiece)
    }
	if o := c.old[rel]; o != nil && o.kind == protEntFile && o.ctime != 0 && o.ctime == e.ctime && o.ino == e.ino &&
		o.size == e.size && o.mtime == e.mtime && c.reusable(o.rows) &&
        (!sealed || (until>0)==slices.ContainsFunc(o.rows,func(r protMetaRow)bool{return r.pack==protPackLive})) {
		e.rows = o.rows
        if until>0 {
            if err:=c.makeParity(rel,f,&e,until);err!=nil{return err}
        }
		c.ents = append(c.ents, e)
		return nil
	}'''
assert f.count(a)==1;f=f.replace(a,b,1)
a='''	if err := c.read(&e, f, 0, e.size, h); err != nil {
		return fmt.Errorf("protect: reading %s: %w", rel, err)
	}'''
b='''    c.live=until
    err = c.read(&e,f,0,e.size,h)
    c.live=0
    if err!=nil {
		return fmt.Errorf("protect: reading %s: %w", rel, err)
	}'''
assert f.count(a)==1;f=f.replace(a,b,1)
a='''	c.ents = append(c.ents, e)
	return nil
}'''
b='''    if until>0 {
        if err:=c.makeParity(rel,f,&e,until);err!=nil{return err}
    }
	c.ents = append(c.ents, e)
	return nil
}'''
assert f.count(a)==1;f=f.replace(a,b,1);s=s[:i]+f+s[j:]
rep('''	segCopies := flags.Bool("segment-copies", false, "init: beside the store, keep a copy of the open segments (also their loss is covered) instead of the parity of their pieces (damage to any m pieces of 16)")''','''	segCopies := flags.Bool("segment-copies", false, "init: beside the store, keep a copy of the open segments (also their loss is covered) instead of the parity of their pieces (damage to any m pieces of 16)")
    journalParity:=flags.Bool("journal-parity",false,"init: beside the store, keep parity of complete sealed journal rows (not loss of the entire file)")''')
rep('''SharedDevice: *shared, SegmentCopies: *segCopies}''','''SharedDevice: *shared, SegmentCopies: *segCopies,JournalParity:*journalParity}''')
rep('''	Copies  bool        `json:"segment_copies,omitempty"` // open segments copied whole beside the store, not by parity rows (DF232)''','''	Copies  bool        `json:"segment_copies,omitempty"` // open segments copied whole beside the store, not by parity rows (DF232)
    JournalParity bool `json:"journal_parity,omitempty"` // explicit local sealed-journal piece protection''')
rep('''Classes: c.Classes, Copies: len(c.Domains) == 0 && c.SegmentRows != protSegmentParity}''','''Classes: c.Classes, Copies: len(c.Domains) == 0 && c.SegmentRows != protSegmentParity,JournalParity:c.JournalRows==protSegmentParity}''')
rep('''		if x.Copies {
			cl += " segment-copies"
		}''','''		if x.Copies {
			cl += " segment-copies"
		}
        if x.JournalParity {cl+=" journal-parity"}''')
rep('''SharedDevice: pr.Shared, SegmentCopies: pr.Copies}''','''SharedDevice: pr.Shared, SegmentCopies: pr.Copies,JournalParity:pr.JournalParity}''')
# Sealed journal repair's view needs the exact generation entry for live-row parity.
a='v := &mendView{f: hf, size: he.size, src: m.src}'
assert s.count(a)==2
s=s.replace(a,'v := &mendView{f: hf, size: he.size, src: m.src, ent: he}')
Path(sys.argv[2]).write_text(s)
