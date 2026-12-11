from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
import re
f=p/'src/zeros3.go'
s=f.read_text()
a=s.index('func (s *Store) applyHistoryPrune(')
b=s.index('// applyPruneFrame resolves',a)
original=s[a:b]
trial=original.replace('func (s *Store) applyHistoryPrune(', 'func (s *Store) ma1320TypedApply(',1)
trial=trial.replace('visitPruneFramesBorrowed(res.Versions, frameTarget, func(payload []byte) error {','ma1320VisitTypedFrames(res.Versions, frameTarget, func(p journalPruneHistoryPayload, payload []byte) error {')
trial=trial.replace('p, err := parsePruneHistoryPayload(payload)','p, err := ma1320ValidateGenerated(p, payload)')
assert trial!=original and trial.count('ma1320')==3
header='''package main

import (
 "bytes"
 "encoding/json"
 "errors"
 "fmt"
 "reflect"
 "strings"
 "testing"
 "unicode/utf8"
)

// Invalid UTF-8 in a caller-constructed name must still be normalized
// by Go's JSON codec, not sent to lookup in its original form.
func ma1320ValidateGenerated(p journalPruneHistoryPayload, payload []byte) (journalPruneHistoryPayload, error) {
 if len(p.Entries)==0 { return p, errors.New("prune-history: trailing data or no entries") }
 for _, e := range p.Entries {
  if !utf8.ValidString(e.Bucket) || !utf8.ValidString(e.Key) { return parsePruneHistoryPayload(payload) }
 }
 for _, e := range p.Entries {
  if e.Bucket=="" || e.Key=="" || len(e.VersionIDs)==0 { return p, errors.New("prune-history: malformed entry") }
  for _, id := range e.VersionIDs {
   if !utf8.ValidString(id) { return parsePruneHistoryPayload(payload) }
   if _, ok :=nsParseUUID(id); !ok { return p, fmt.Errorf("prune-history: malformed version ID %q",id) }
  }
 }
 return p,nil
}

func TestMA1320TypedFrameEquivalence(t *testing.T) {
 ids := []string{"00112233-4455-6677-8899-aabbccddeeff","ffeeddcc-bbaa-9988-7766-554433221100"}
 for _, name := range []string{"normal/object", "utf8/世界/<>&", "quotes/"+string(rune(92))+"/hello"+string(rune(10)), "unicode/"+string(rune(0x2028)), "legacy-byte/"+string([]byte{0xfe})} {
  seq := []historyPruneVersion{
   {Bucket:"b", Key:name, VersionID:ids[0]},
   {Bucket:"b", Key:name, VersionID:ids[1]},
   {Bucket:"b", Key:"another/key", VersionID:ids[0]},
  }
  for _, target := range []int{40,80,32768} {
   owned,e:=buildPruneFrames(seq,target);mustOK(t,e)
   at:=0
   mustOK(t,ma1320VisitTypedFrames(seq,target,func(p journalPruneHistoryPayload,b []byte)error{
    if !bytes.Equal(owned[at],b){t.Fatal("journal encoding changed")}
    got,e:=ma1320ValidateGenerated(p,b);mustOK(t,e)
    ref,e:=parsePruneHistoryPayload(b);mustOK(t,e)
    if !reflect.DeepEqual(got,ref){t.Fatalf("%q: typed validation or JSON normalization mismatch",name)}
    at++; return nil
   }))
   if at!=len(owned){t.Fatal("frame count changed")}
  }
 }
 for _, id := range []string{"",strings.Repeat("g",32),"00112233445566778899AABBCCDDEEFF","00112233-4455-6677-8899-AABBCCDDEEFF"} {
  seq:=[]historyPruneVersion{{Bucket:"b",Key:"key",VersionID:id}}
  mustOK(t,ma1320VisitTypedFrames(seq,32768,func(p journalPruneHistoryPayload,b []byte)error{
   _,a:=ma1320ValidateGenerated(p,b)
   _,z:=parsePruneHistoryPayload(b)
   if a==nil||z==nil||a.Error()!=z.Error(){t.Fatal("ordinary ID validation differed",a,z)}
   return nil
  }))
 }
}

func ma1320VisitTypedFrames(vs []historyPruneVersion, target int, use func(journalPruneHistoryPayload, []byte) error) error {
 var buffer bytes.Buffer
 encoder:=json.NewEncoder(&buffer)
 return walkPruneFrameEntries(vs,target,func(frame journalPruneHistoryPayload)error{
  buffer.Reset()
  if e:=encoder.Encode(frame);e!=nil{return e}
  encoded:=buffer.Bytes()
  if len(encoded)==0 || encoded[len(encoded)-1]!='\\n' {return errors.New("prune-history: encoder did not terminate the frame")}
  return use(frame,encoded[:len(encoded)-1:len(encoded)-1])
 })
}
'''
# Keep the experimental apply outside the engine and borrow both slices
# only through the synchronously completed journal commit.
(p/'src/ma1320_trial_test.go').write_text(header+'\n'+trial)
x=(q/'ma1314/src/ma1314_test.go').read_text()
i=x.index('func (s *Store) ma1314PreviousApply(')
j=x.index('func TestMA1314RealFrameBudget',i)
x=x[:i]+x[j:]
x=x.replace('TestMA1314RealFrameBudget','TestMA1320TypedApply').replace('copyStore.ma1314PreviousApply','copyStore.applyHistoryPrune')
x,n=re.subn(r'(\} else \{\s*e = copyStore\.)applyHistoryPrune',r'\1ma1320TypedApply',x)
assert n==1
x=x.replace('{"production", 768, 46, pruneFrameTargetBytes},','{"production", 768, 46, pruneFrameTargetBytes},\n        {"wide-keys", 2304, 6, pruneFrameTargetBytes},')
(p/'src/ma1320_test.go').write_text(x)
