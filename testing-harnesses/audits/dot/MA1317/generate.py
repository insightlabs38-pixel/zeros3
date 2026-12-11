from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1312/src/zeros3.go').read_text()
i=s.index('func visitPruneFrames(');j=s.index('// ApplyHistoryPrune durably',i)
original=s[i:j]
g=original.replace('func visitPruneFrames(vs []historyPruneVersion, target int, use func([]byte) error) error {',
                   'func walkPruneFrameEntries(vs []historyPruneVersion,target int,use func(journalPruneHistoryPayload)error)error{',1)
a='''b, e := json.Marshal(rb)
		if e != nil {
			return e
		}
		if e := use(b); e != nil {
			return e
		}'''
assert g.count(a)==1
g=g.replace(a,'if e:=use(rb);e!=nil{return e}')
visitors='''// visitPruneFrames hands the consumer owned payload bytes.
func visitPruneFrames(vs []historyPruneVersion,target int,use func([]byte)error)error{
 return walkPruneFrameEntries(vs,target,func(frame journalPruneHistoryPayload)error{
   b,e:=json.Marshal(frame);if e!=nil{return e}
   return use(b)
 })
}

// visitPruneFramesBorrowed hands the synchronous apply consumer a
// slice valid until use returns. The standard encoder appends one
// newline, which is not part of the existing journal payload.
func visitPruneFramesBorrowed(vs []historyPruneVersion,target int,use func([]byte)error)error{
 var buffer bytes.Buffer
 encoder:=json.NewEncoder(&buffer)
 return walkPruneFrameEntries(vs,target,func(frame journalPruneHistoryPayload)error{
   buffer.Reset()
   if e:=encoder.Encode(frame);e!=nil{return e}
   encoded:=buffer.Bytes()
   if len(encoded)==0 || encoded[len(encoded)-1]!='\\n' {return errors.New("prune-history: encoder did not terminate the frame")}
   return use(encoded[:len(encoded)-1:len(encoded)-1])
 })
}
'''
s=s[:i]+g+'\n'+visitors+'\n'+s[j:]
a='err := visitPruneFrames(res.Versions, frameTarget,'
assert s.count(a)==1
s=s.replace(a,'err := visitPruneFramesBorrowed(res.Versions, frameTarget,',1)
(p/'src/zeros3.go').write_text(s)
t=(p.parent/'ma1312/src/ma1312_test.go').read_text().replace('ma1312','ma1317').replace('MA1312DurableStreamingFrames','MA1317BorrowedFrameRestore')
(p/'src/ma1317_test.go').write_text(t)
