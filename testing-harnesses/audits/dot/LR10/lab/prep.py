from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('type optSched struct {')
b=s.index('// OptSchedStatus',a)
t=s[a:b].replace('type optSched struct {','''type optSched struct {
    // Local research arms, selected independently for each scheduler.
    lr10Mode uint8
    lr10Valid bool
    lr10Min lr10Deadline
    lr10MinOK bool
    lr10Heap []lr10Deadline
    lr10Index map[optScope]int
''',1)
s=s[:a]+t+s[b:]
s=s.replace('f.last, f.bytes = now, f.bytes+n','f.last, f.bytes = now, f.bytes+n\n if q.lr10Mode!=0 && q.lr10Valid {q.lr10Note(sc,f.dueAt(q.settle,q.maxDelay))}',1)
s=s.replace('clear(q.fams)\n}', 'clear(q.fams)\n q.lr10Invalidate()\n}',1)
a=s.index('func (q *optSched) finish('); b=s.index('func (q *optSched) status(',a)
s=s[:a]+s[a:b].replace('q.running = false','q.running = false\n if out==optConverged||out==optStuck {q.lr10Invalidate()}',1)+s[b:]
a=s.index('func (q *optSched) nextDue(');b=s.index('// take selects',a)
s=s[:a]+'''
type lr10Deadline struct { scope optScope; when time.Time }

func (q *optSched) lr10Invalidate(){ q.lr10Valid=false }

// lr10Fix restores a typed, unique-entry deadline heap. Equal deadlines need
// no ordering rule here: the exact native take() still orders every due family.
func(q *optSched) lr10Swap(a,b int) {
    h:=q.lr10Heap
    h[a],h[b]=h[b],h[a]
    q.lr10Index[h[a].scope]=a
    q.lr10Index[h[b].scope]=b
}
func(q *optSched) lr10Down(i int){
    h:=q.lr10Heap
    for {
        j:=i*2+1
        if j>=len(h){break}
        if j+1<len(h)&&h[j+1].when.Before(h[j].when){j++}
        if !h[j].when.Before(h[i].when){break}
        q.lr10Swap(i,j);i=j
    }
}
func(q *optSched) lr10Fix(i int) {
    h:=q.lr10Heap
    if i>0 && h[i].when.Before(h[(i-1)/2].when){
        for i>0 {
            p:=(i-1)/2
            if !h[i].when.Before(h[p].when){break}
            q.lr10Swap(i,p); i=p
        }
        return
    }
    q.lr10Down(i)
}

// lr10Note is called under q.mu. An invalid table is rebuilt on the next peek.
func(q *optSched) lr10Note(sc optScope,at time.Time) {
    if q.lr10Mode==0 || !q.lr10Valid {return}
    if q.lr10Mode==2 {
        i,ok:=q.lr10Index[sc]
        if !ok{
            i=len(q.lr10Heap)
            q.lr10Heap=append(q.lr10Heap,lr10Deadline{sc,at})
            q.lr10Index[sc]=i
        }else{
            if q.lr10Heap[i].when.Equal(at){return}
            q.lr10Heap[i].when=at
        }
        q.lr10Fix(i)
        return
    }
    if !q.lr10MinOK || at.Before(q.lr10Min.when){q.lr10Min=lr10Deadline{sc,at};q.lr10MinOK=true;return}
    if q.lr10Mode==1 && sc==q.lr10Min.scope && at.After(q.lr10Min.when){q.lr10Invalidate()}
}

// lr10Due holds q.mu, consumes the same authoritative family timestamps,
// and leaves native take/finish semantics untouched.
func(q *optSched) lr10Due(now time.Time) (time.Time,bool) {
    var at time.Time
    found:=false
    if q.lr10Mode==0 {return q.lr10NativeAgenda()}else{
        if q.lr10Mode==3 && q.lr10Valid && q.lr10MinOK && !q.lr10Min.when.After(now) {
            // Allow an earlier speculative peek, but repair it before a
            // due or overdue return; avoid a timer busy loop.
            if f:=q.fams[q.lr10Min.scope];f==nil||!f.dueAt(q.settle,q.maxDelay).Equal(q.lr10Min.when){q.lr10Invalidate()}
        }
        if !q.lr10Valid{
            if q.lr10Mode==2{
                clear(q.lr10Heap)
                q.lr10Heap=q.lr10Heap[:0]
                if q.lr10Index==nil{q.lr10Index=make(map[optScope]int,len(q.fams))}else{clear(q.lr10Index)}
                for sc,f:=range q.fams{
                    q.lr10Index[sc]=len(q.lr10Heap)
                    q.lr10Heap=append(q.lr10Heap,lr10Deadline{sc,f.dueAt(q.settle,q.maxDelay)})
                }
                for i:=len(q.lr10Heap)/2-1;i>=0;i--{q.lr10Down(i)}
            }else{
                q.lr10Min=lr10Deadline{}
                q.lr10MinOK=false
                for sc,f:=range q.fams{
                    t:=f.dueAt(q.settle,q.maxDelay)
                    if !q.lr10MinOK||t.Before(q.lr10Min.when){q.lr10Min=lr10Deadline{sc,t};q.lr10MinOK=true}
                }
            }
            q.lr10Valid=true
        }
        if q.lr10Mode==2{
            if len(q.lr10Heap)>0{at,found=q.lr10Heap[0].when,true}
        }else{at,found=q.lr10Min.when,q.lr10MinOK}
    }
    if q.all!=nil{
        t:=q.all.dueAt(q.settle,q.maxDelay)
        if !found||t.Before(at){at,found=t,true}
    }
    if found && at.Before(q.notBefore){at=q.notBefore}
    return at,found
}

func (q *optSched) nextDue() (time.Time, bool) {
    q.mu.Lock()
    defer q.mu.Unlock()
    if q.lr10Mode==0 {
        at,found:=q.lr10NativeAgenda()
        return time.Now().Add(at.Sub(q.now())),found
    }
    now:=q.now()
    at,found:=q.lr10Due(now)
    // The runner's timer is real time; a test clock is translated to it.
    return time.Now().Add(at.Sub(now)),found
}

'''+s[b:]
orig=Path(sys.argv[1]).read_text()
a=orig.index('func (q *optSched) nextDue()')
b=orig.index('// take selects',a)
body=orig[a:b].replace('nextDue()','lr10NativeAgenda()').replace('\tq.mu.Lock()\n\tdefer q.mu.Unlock()\n','').replace('return time.Now().Add(at.Sub(q.now())), found','return at, found')
start=s.index('type lr10Deadline struct')
s=s[:start]+body+s[start:]
Path(sys.argv[2]).write_text(s)
