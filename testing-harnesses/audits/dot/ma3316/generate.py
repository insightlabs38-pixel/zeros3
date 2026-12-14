from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
q='''if dec.More() || len(p.Entries) == 0 {
\t\treturn p, errors.New("prune-history: trailing data or no entries")
\t}
\tfor _, e := range p.Entries {'''
# Keep the JSON framing check in the incumbent parser; share row verification.
i=s.index("func parsePruneHistoryPayload(")
j=s.index("\n// removeHistoryLocked",i)
v=s[i:j]
assert v.count(q)==1
v=v.replace(q,'''if dec.More() {
        return p,errors.New("prune-history: trailing data or no entries")
    }
    return p,ma3316ValidatePrune(p)
}
func ma3316ValidatePrune(p journalPruneHistoryPayload) error {
    if len(p.Entries)==0{return errors.New("prune-history: trailing data or no entries")}
    for _,e:=range p.Entries {''')
v=v.replace('return p, errors.New("prune-history: malformed entry")','return errors.New("prune-history: malformed entry")').replace('return p, fmt.Errorf("prune-history: malformed version ID %q", id)','return fmt.Errorf("prune-history: malformed version ID %q", id)').replace("return p, nil","return nil")
s=s[:i]+v+s[j:]
i=s.index("func (s *Store) applyHistoryPrune(")
j=s.index("// nsPublishNow",i)
v=s[i:j]
q='''frames, err := buildPruneFrames(res.Versions, frameTarget)
\tif err != nil {
\t\treturn err
\t}'''
assert v.count(q)==1
v=v.replace(q,'''var frames [][]byte
    var err error
    if !ma3316Streaming.Load(){
        frames,err=buildPruneFrames(res.Versions,frameTarget)
        if err!=nil{return err}
    }''')
q='''for _, payload := range frames {
\t\tp, err := parsePruneHistoryPayload(payload)
\t\tif err != nil {
\t\t\treturn err
\t\t}
\t\tfireTestHook(hookPruneBeforeFrame)
\t\tif err := s.applyPruneFrame(res, p, payload); err != nil {
\t\t\treturn err
\t\t}
\t\tres.JournalFrames++
\t\tfireTestHook(hookPruneAfterFrame)
\t}'''
assert v.count(q)==1
v=v.replace(q,'''consume:=func(p journalPruneHistoryPayload,payload []byte,typed bool)error{
        p,err:=ma3316AcceptPrune(p,payload,typed&&ma3316Typed.Load())
        if err!=nil{return err}
        fireTestHook(hookPruneBeforeFrame)
        if err:=s.applyPruneFrame(res,p,payload);err!=nil{return err}
        res.JournalFrames++
        fireTestHook(hookPruneAfterFrame)
        return nil
    }
    if ma3316Streaming.Load(){
        if err=ma3316PruneFrames(res.Versions,frameTarget,func(p journalPruneHistoryPayload,b []byte)error{return consume(p,b,true)});err!=nil{return err}
    }else{
        for _,payload:=range frames{
            if err=consume(journalPruneHistoryPayload{},payload,false);err!=nil{return err}
        }
    }''')
s=s[:i]+v+s[j:]
i=s.index("func buildPruneFrames(");j=s.index("\n// ApplyHistoryPrune",i)
v=s[i:j]
v=v.replace("func buildPruneFrames(vs []historyPruneVersion, target int) ([][]byte, error) {\n\tvar frames [][]byte",
'''func ma3316PruneFrames(vs []historyPruneVersion, target int, visit func(journalPruneHistoryPayload,[]byte)error) error {''')
assert v.count("frames = append(frames, b)")==1
v=v.replace("frames = append(frames, b)","if err:=visit(cur,b);err!=nil{return err}")
v=v.replace("return nil, err","return err").replace("return frames, nil","return nil")
s+="\nvar ma3316Streaming,ma3316Typed atomic.Bool\n"+v+'''
func ma3316AcceptPrune(p journalPruneHistoryPayload,b []byte,typed bool)(journalPruneHistoryPayload,error) {
    if !typed{return parsePruneHistoryPayload(b)}
    for _,e:=range p.Entries{
        if !utf8.ValidString(e.Bucket)||!utf8.ValidString(e.Key){return parsePruneHistoryPayload(b)}
        for _,id:=range e.VersionIDs{
            if !utf8.ValidString(id){return parsePruneHistoryPayload(b)}
        }
    }
    return p,ma3316ValidatePrune(p)
}
'''
b.write_text(s)
