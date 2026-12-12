from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
def rep(old,new):
 global s
 assert s.count(old)==1,old
 s=s.replace(old,new)
rep('''// disown hands the pending records, views included, to the caller; the owned
// buffers are then left to the collector instead of being recycled.
func (k *segSink) disown() []segRecord {
	recs := k.recs
	k.recs, k.bytes, k.own = nil, 0, nil
	return recs
}''','''// disown transfers the pending records and the owner of their chunk views.
func (k *segSink) disown() ([]segRecord,*cdcChunker) {
	recs,owner := k.recs,k.own
	k.recs, k.bytes, k.own = nil, 0, nil
	return recs,owner
}''')
a=s.index('func (s *Store) prepareDeferred('); b=s.index('// txnRedo ',a)
x=s[a:b]
x=x.replace('recs []segRecord, ok bool','recs []segRecord, owner *cdcChunker, ok bool')
x=x.replace('sum, nil, false','sum, nil, nil, false')
x=x.replace('recs = append(recs, ss.disown()...)','''owned,body:=ss.disown()
   recs=append(recs,owned...)
   owner=body''')
x=x.replace('sum, recs, true','sum, recs, owner, true')
s=s[:a]+x+s[b:]
rep('''var recs []segRecord
		var ok bool
		id, sum, recs, ok, err = s.prepareDeferred(i.man, i.ingested)''','''var recs []segRecord
		var ok bool
        var owner *cdcChunker
		id, sum, recs, owner, ok, err = s.prepareDeferred(i.man, i.ingested)
        if owner!=nil && ma1791Recycle {
         // The queue sets its result only after every caller has finished
         // reading the views. A deferred release also handles pre-submit hooks.
         defer owner.release()
        }''')
s+='\nvar ma1791Recycle bool\n'
p.write_text(s)
