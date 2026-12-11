from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1308/src/zeros3.go').read_text()
def take(src,a,b):
 i=src.index(a);j=src.index(b,i);return src[i:j]
flat=take(s,'func buildPruneFrames(','// ApplyHistoryPrune durably')
pre=take(s,'func (s *Store) applyHistoryPrune(','// applyPruneFrame resolves')
visit=flat.replace('func buildPruneFrames(vs []historyPruneVersion, target int) ([][]byte, error) {',
                   'func visitPruneFrames(vs []historyPruneVersion,target int,use func([]byte)error)error{',1)
visit=visit.replace('\tvar frames [][]byte\n','').replace('return nil, e','return e').replace('frames = append(frames, b)','if e:=use(b);e!=nil{return e}').replace('return frames, nil','return nil')
assert 'frames = append' not in visit and 'use(b)' in visit
collector='''func buildPruneFrames(vs []historyPruneVersion,target int)([][]byte,error){
 var frames [][]byte
 err:=visitPruneFrames(vs,target,func(p []byte)error{frames=append(frames,p);return nil})
 if err!=nil{return nil,err};return frames,nil
}

'''
s=s.replace(flat,collector+visit,1)
i=pre.index('frames, err := buildPruneFrames')
j=pre.index('\n\t\tp, err := parsePruneHistoryPayload',i)
a='''// A frame contains only strings and slices of strings; encoding it
 // needs no user-defined marshaler. Keep only the current wire frame
 // live as the journal commits each of them in the original order.
 started:=false
 err:=visitPruneFrames(res.Versions,frameTarget,func(payload []byte)error{
  if !started{
   fireTestHook(hookPruneBeforeFormat)
   if err:=s.ensureStoreFormat(storeFormatVersionHistoryPrune);err!=nil{return fmt.Errorf("upgrading store format: %w",err)}
   fireTestHook(hookPruneAfterFormat)
   started=true
  }'''
nextpre=pre[:i]+a+pre[j:]
x='''fireTestHook(hookPruneAfterFrame)
	}
	res.Applied = true'''
assert nextpre.count(x)==1
nextpre=nextpre.replace(x,'''fireTestHook(hookPruneAfterFrame)
        return nil
    })
    if err!=nil{return err}
    res.Applied = true''')
s=s.replace(pre,nextpre,1)
(p/'src/zeros3.go').write_text(s)
actual=(p.parent/'ma1309/src/ma1309_test.go').read_text()
actual=actual[actual.index('func TestMA1309DurablePruneFramePortfolio('):]
actual=actual.replace('TestMA1309DurablePruneFramePortfolio','TestMA1312DurableStreamingFrames').replace('ma1309LegacyApply','ma1312PreviousApply')
header='''package main
import("crypto/sha256";"fmt";"os";"reflect";"runtime";"testing";"time")
'''
reference=pre.replace('func (s *Store) applyHistoryPrune(','func (s *Store) ma1312PreviousApply(',1)
(p/'src/ma1312_test.go').write_text(header+reference+actual)
