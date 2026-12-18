from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
def edit(old,new):
    global s
    assert s.count(old)==1,old
    s=s.replace(old,new)
edit('''if dec.More() || len(p.Entries) == 0 {
		return p, errors.New("prune-history: trailing data or no entries")
	}
	for _, e := range p.Entries {''','''if dec.More() {
        return p, errors.New("prune-history: trailing data or no entries")
    }
    return p, validatePruneHistoryPayload(p)
}
func validatePruneHistoryPayload(p journalPruneHistoryPayload) error {
    if len(p.Entries)==0 {return errors.New("prune-history: trailing data or no entries")}
    for _, e := range p.Entries {''')
edit('return p, errors.New("prune-history: malformed entry")','return errors.New("prune-history: malformed entry")')
edit('return p, fmt.Errorf("prune-history: malformed version ID %q", id)','return fmt.Errorf("prune-history: malformed version ID %q", id)')
i=s.index("func validatePruneHistoryPayload(");j=s.index("\n// removeHistoryLocked",i)
v=s[i:j]
assert v.count("return p, nil")==1
s=s[:i]+v.replace("return p, nil","return nil")+s[j:]
edit('''	var frames [][]byte
	var cur journalPruneHistoryPayload''','''    var frames [][]byte
    err:=visitPruneFrames(vs,target,func(_ journalPruneHistoryPayload,b []byte) error {
        frames=append(frames,b)
        return nil
    })
    if err!=nil{return nil,err}
    return frames,nil
}

// visitPruneFrames serializes one frame at a time; payload fields are ordinary
// strings and slices and cannot give Marshal a type-specific encoding error.
func visitPruneFrames(vs []historyPruneVersion,target int,visit func(journalPruneHistoryPayload,[]byte)error) error {
	var cur journalPruneHistoryPayload''')
edit('''		frames = append(frames, b)
		cur, size''','''        if err:=visit(cur,b);err!=nil{return err}
		cur, size''')
i=s.index("func visitPruneFrames(");j=s.index("\n// ApplyHistoryPrune",i)
v=s[i:j].replace('return nil, err','return err').replace('return frames, nil','return nil')
s=s[:i]+v+s[j:]
edit('''	frames, err := buildPruneFrames(res.Versions, frameTarget)
	if err != nil {
		return err
	}
''','')
edit('''	for _, payload := range frames {
		p, err := parsePruneHistoryPayload(payload)
''','''    if err:=visitPruneFrames(res.Versions,frameTarget,func(p journalPruneHistoryPayload,payload []byte) error {
        p,err:=acceptEncodedPruneFrame(p,payload)
''')
edit('''		fireTestHook(hookPruneAfterFrame)
	}
	res.Applied = true''','''		fireTestHook(hookPruneAfterFrame)
        return nil
    });err!=nil{return err}
	res.Applied = true''')
i=s.index("\n// ApplyHistoryPrune")
s=s[:i]+'''
// Generated JSON has exactly the typed entries, except for the encoder's
// normalization of invalid UTF-8. Use the normal reader on that rare path
// so both the application and the error text agree with replay.
func acceptEncodedPruneFrame(p journalPruneHistoryPayload,b []byte)(journalPruneHistoryPayload,error) {
    for _,e:=range p.Entries {
        if !utf8.ValidString(e.Bucket)||!utf8.ValidString(e.Key){return parsePruneHistoryPayload(b)}
        for _,id:=range e.VersionIDs {
            if !utf8.ValidString(id){return parsePruneHistoryPayload(b)}
        }
    }
    return p,validatePruneHistoryPayload(p)
}
'''+s[i:]
b.write_text(s)
