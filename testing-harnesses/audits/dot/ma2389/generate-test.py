from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text().replace('MA2382','MA2389').replace('ma2382','ma2389').replace('WindowedCollectPacing','WindowedEnvelopeQuota')
def sub(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
sub('ma2389Mode.Store(uint32(mode))','''ma2389Mode.Store(uint32(mode))
 budget,e:=strconv.ParseInt(os.Getenv("MA2389_BUDGET"),10,64);mustOK(t,e)
 rgWinBudget=budget<<20''')
sub('||ma2389Calls.Load()<2','')
sub('rep,ma2389Calls.Load()','rep')
sub(' calls=%d','')
sub('limit=%s sha=%x pairs=%d forced=%d gc=%d forcetotal=%d','budget=%d sha=%x builds=%d hits=%d decoded=%d kept=%d plan_hits=%d gc=%d')
sub('os.Getenv("GOMEMLIMIT"),h.Sum(nil),ma2389Calls.Load(),ma2389Forced.Load(),after.NumGC-before.NumGC,after.NumForcedGC-before.NumForcedGC','budget,h.Sum(nil),st.IndexBuilds,st.IndexHits,st.SourceDecodes,st.PlansKept,st.PlanHits,after.NumGC-before.NumGC')
sub('[]string{"160MiB","768MiB"}','[]string{"24","96"}')
sub('"GOMEMLIMIT="+limit','"GOMEMLIMIT=768MiB","MA2389_BUDGET="+limit')
assert not any(x in s for x in ('ma2389Calls','ma2389Forced'))
Path(sys.argv[2]).write_text(s)
