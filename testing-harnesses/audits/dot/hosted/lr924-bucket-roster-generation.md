# LR924: exact cache invalidation for detached namespace listing

Independent hosted model, not a change to ZeroS3. While MA3484
prices dropping the lock after the copy, explore what must hold if
repeated wide reads ever justify additionally reusing sorted output.

- [DeLFS, OSDI 2026](https://www.usenix.org/conference/osdi26/presentation/ahn):
  separates critical from deferrable work; our single-store question
  is whether the existing copy is an adequate linearization point.
- [FalconFS, NSDI 2026](https://www.usenix.org/system/files/nsdi26-xu.pdf):
  directory routing and request merging depend on explicit
  consistency rules; local immutable roster reuse is a much narrower idea.
- [Cheetah, EuroSys 2025](https://home.cse.ust.hk/~kaichen/papers/cheetah-eurosys25.pdf):
  separates metadata-path cost from payload writes; its distributed
  order, idempotence assumptions and throughput are not borrowed.

Exhaustively interleave two captures/publish steps, two independent
delete/create sequences, and an additional lookup. Check the returned
names *and* creation stamps against the namespace at capture. Count
only complete schedules, not occurrences. A same-count cache accepted
stale data in 2,660 / 22,680 schedules. Mutation-generation gating
accepted none. A same-key re-create and a same-count substitution can
both change the response despite identical count. An in-flight read
may complete using its already captured view; it must not publish it
for a later epoch.

Pinned source writes the bucket map from journal hydration/replay and
live create/delete. Any future cache invalidation needs all effective
paths, while a detached copy requires no version counter or new
recovery behavior. A public ListBuckets return value is mutable;
an internal immutable snapshot cannot simply be given to callers.
Do not add cache/invalidation machinery unless measured same-epoch
repeated listing still dominates after moving the sort.

Reproduce:
```js
function audit() {
  const strands=[["cap0","pub0"],["cap1","pub1"],["deleteA","createA"],["deleteB","createC"],["probe"]];
  const cases=[];
  function order(prefix,pos){
    if(prefix.length===9){cases.push(prefix);return}
    for(let i=0;i<strands.length;i++) if(pos[i]<strands[i].length){
      const n=pos.slice();n[i]++;
      order(prefix.concat(strands[i][pos[i]]),n);
    }
  }
  order([],strands.map(()=>0));
  const result={};
  for(const mode of ["count","generation"]){
    let staleSchedules=0, hits=0, rejected=0, first=null;
    for(const trace of cases){
      const map=new Map([["a",1],["b",2]]);
      const pending=[];
      let gen=0,cache=null,wrong=false;
      const snap=()=>JSON.stringify([...map].sort());
      const key=()=>mode==="generation"?gen:map.size;
      for(const e of trace){
        if(e.startsWith("cap")||e==="probe"){
          const k=key(),actual=snap();
          const start=cache?.key===k?cache:{key:k,view:actual};
          if(cache===start) hits++;
          if(start.view!==actual) {wrong=true;first??={trace,at:e,got:start.view,expected:actual}}
          if(e!=="probe")pending[e.at(-1)]=start;
        }else if(e.startsWith("pub")){
          const m=pending[e.at(-1)];
          if(m.key===key())cache=m;else rejected++;
        }else{
          gen++;
          if(e==="deleteA")map.delete("a");
          if(e==="deleteB")map.delete("b");
          if(e==="createA")map.set("a",3);
          if(e==="createC")map.set("c",4);
        }
      }
      if(wrong)staleSchedules++;
    }
    result[mode]={schedules:cases.length,staleSchedules,hits,rejected,first};
  }
  return result;
}
console.log(audit());
```
