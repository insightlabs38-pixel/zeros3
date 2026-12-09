// Exhaustive abstract interleavings, not native Go or filesystem validation.
// pc: 0 start, 1 first append, 2 recover, 3 retry, 4 done.
// Capacity model: while reserve is named, all appends receive ENOSPC;
// after removal, appends succeed unless pressure is configured persistent.
export function explore(policy, owners, persistent, initialReserve) {
   const counters={states:0,terminal:0,allRecovered:0,oldNotRetried:0,wrongScopedRetry:0,maxRetries:0};
   const initial={reserve:initialReserve,epochs:initialReserve?[0,0]:[5,7],q:owners.map(owner=>({owner,pc:0,before:0,retries:0,ok:false}))};
   const seen=new Set(),outcomes=new Set(),settle=s=>s.q.every(q=>q.pc===4);
   function visit(s){
     const key=JSON.stringify(s);if(seen.has(key))return;seen.add(key);counters.states++;
     for(const q of s.q) {if(q.retries>1)throw Error("unbounded retry"); counters.maxRetries=Math.max(counters.maxRetries,q.retries);}
     if(settle(s)){
       counters.terminal++;outcomes.add(s.q.map(q=>q.ok?1:0).join(""));
       if(s.q.every(q=>q.ok))counters.allRecovered++;
       if(!initialReserve&&persistent&&s.q.every(q=>q.retries===0))counters.oldNotRetried++;
       if(!initialReserve&&persistent&&s.q.some(q=>q.retries>0))counters.wrongScopedRetry++;
       return;
     }
     for(let i=0;i<s.q.length;i++){
       if(s.q[i].pc===4)continue;
       const n=JSON.parse(key),q=n.q[i];
       switch(q.pc){
         case 0:q.before=n.epochs[q.owner];q.pc=1;break;
         case 1:if(n.reserve||persistent)q.pc=2;else{q.ok=true;q.pc=4};break;
         case 2:{
           const removed=n.reserve;
           if(removed){n.reserve=false;n.epochs[q.owner]++}
           if(removed||(policy==="epoch"&&n.epochs[q.owner]!==q.before)){q.retries++;q.pc=3}else q.pc=4;
           break;
         }
         case 3:q.ok=!n.reserve&&!persistent;q.pc=4;break;
       }
       visit(n);
     }
   }
   visit(initial);
   return {...counters,outcomes:[...outcomes].sort()};
}
export function matrix() {
 const out=[];
 for(const policy of ["stock","epoch"])for(const owners of [[0,0],[0,1],[0,0,0],[0,1,0]])for(const [persistent,reserve] of [[false,true],[true,true],[true,false]])out.push({policy,owners,persistent,reserve,...explore(policy,owners,persistent,reserve)});
 return out;
}
if(typeof process!=="undefined"&&process.argv[1]) console.log(JSON.stringify(matrix(),null,2));
