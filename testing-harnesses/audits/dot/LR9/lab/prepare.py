from pathlib import Path
import sys
base=Path(sys.argv[1]).read_text()
a=base.index('func (s *Store) stageRecordsParallel(')
b=base.index('\n// publishPack verifies',a)
stage=base[a:b]
helpers="""// LR9 research-only switches; tests set them before starting the stage and never while it runs.
var lr9Mode int
var lr9Observe func(prepare, writerWait time.Duration)

func lr9Order(batch []compactCandidate, workers, mode int, order *[stageWindowRecords]uint8) bool {
    if mode == 0 || len(batch) < 2*workers || len(batch) < 8 { return false }
    // Limit priority scheduling to windows with a substantial size spread.
    low, high := batch[0].size, batch[0].size
    for _, c := range batch[1:] { low,high=min(low,c.size),max(high,c.size) }
    if high < 16<<10 || low >= (high+1)/2 { return false }
    if mode == 2 {
        for i := range batch { order[i]=uint8(i) }
        slices.SortFunc(order[:len(batch)], func(a,b uint8) int{
            return cmp.Or(cmp.Compare(batch[b].size,batch[a].size),cmp.Compare(a,b))
        })
        return true
    }
    // Size priority with stable ties and linear construction: four geometric classes.
    // A cohort of 16 bounds source locality disruption for the third arm.
    cohort:=len(batch)
    if mode == 3 { cohort=min(16,cohort) }
    for start:=0; start<len(batch); start+=cohort {
        end:=min(start+cohort,len(batch))
        var count [4]int
        var classes [stageWindowRecords]uint8
        for i:=start;i<end;i++ {
            n:=batch[i].size
            k:=0
            switch {
            case n>=high/2:k=3
            case n>=high/4:k=2
            case n>=high/8:k=1
            }
            classes[i]=uint8(k)
            count[k]++
        }
        next:=[4]int{start+count[3]+count[2]+count[1],start+count[3]+count[2],start+count[3],start}
        for i:=start;i<end;i++ {
            k:=classes[i]
            order[next[k]]=uint8(i)
            next[k]++
        }
    }
    return true
}

"""
stage=stage.replace('out := make([]stagedRecord, hi-lo)','out := make([]stagedRecord, hi-lo)\nvar order [stageWindowRecords]uint8\npriority := lr9Order(batch[lo:hi],workers,lr9Mode,&order)',1)
stage=stage.replace('r := &out[k]','if priority { k = int(order[k]) }; r := &out[k]',1)
stage=stage.replace('recs []stagedRecord','recs []stagedRecord\nprepare time.Duration',1)
stage=stage.replace('go func() { ch <- window{lo, prepare(lo, hi)} }()','''go func() {
        var tick time.Time
        if lr9Observe != nil { tick=time.Now() }
        recs:=prepare(lo,hi)
        var elapsed time.Duration
        if lr9Observe != nil { elapsed=time.Since(tick) }
        ch<-window{lo,recs,elapsed}
    }()''',1)
stage=stage.replace('w := <-pending','''var tick time.Time
        if lr9Observe != nil { tick=time.Now() }
        w := <-pending
        if lr9Observe != nil { lr9Observe(w.prepare,time.Since(tick)) }''',1)
Path(sys.argv[2]).write_text(base[:a]+helpers+stage+base[b:])
