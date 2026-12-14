// Bounded adjacent retained-history replay: a work model, not a server patch.
function main() {
  let seed=855;
  const int=n=>{seed^=seed<<13;seed^=seed>>>17;seed^=seed<<5;return (seed>>>0)%n};
  const scenarios=["distinct","clustered","interleaved","generation-churn","mixed"];
  let exact=0;
  const summary={};
  const N=256, maxRun=16, maxItems=80;
  function row(e,k) {
    return Array.from({length:N+k%16},(_,i)=>({id:i%47===46?i-1:i,d:(e+1)*1000000+k*1000+i}));
  }
  function wire(v,req) {
    if(req.k<0)return "404:bucket";
    if(req.id===null)return "200:current:"+(req.e*1000+req.k);
    return v===undefined?"404:version":"200:history:"+v.d;
  }
  function replay(req,cap,group) {
    let work=0, extraTargets=0, left=cap;
    let result=[];
    for(let i=0;i<req.length;) {
      const first=req[i];
      let end=i+1;
      if(group && first.k>=0 && first.id!==null) {
        while(end<req.length && end-i<maxRun) {
          const next=req[end];
          if(next.k!==first.k||next.e!==first.e||next.id===null)break;
          end++;
        }
      }
      const wanted=new Set(req.slice(i,end).map(r=>r.id)), found=new Map();
      if(first.k>=0 && first.id!==null) {
        const rows=row(first.e,first.k);
        work+=rows.length;
        for(const v of rows)if(wanted.has(v.id)&&!found.has(v.id))found.set(v.id,v);
      }
      for(let j=i;j<end;j++) {
        const x=wire(found.get(req[j].id),req[j]);
        left-=x.length;
        if(left<0){
          extraTargets+=end-j-1;
          return {reply:"413:no-partial-reply",work,extraTargets};
        }
        result.push(x);
      }
      i=end;
    }
    return {reply:result.join("|"),work,extraTargets};
  }
  for(const scen of scenarios) {
    let stock=0, grouped=0, afterFence=0;
    for(let b=0;b<128;b++){
      const req=Array.from({length:maxItems},(_,i)=>{
        let k=i,e=0,id=int(295);
        if(scen==="clustered")k=Math.floor(i/10)%3;
        if(scen==="interleaved")k=i%3;
        if(scen==="generation-churn"){k=2;e=Math.floor(i/2)}
        if(scen==="mixed"){k=int(3)===0?int(32):Math.floor(i/5)%9;if(i%9===0)id=null;if(i%11===0)k=-1}
        return {k,e,id};
      });
      for(const cap of [20,70,241,680,1800,10000]){
        const a=replay(req,cap,false), c=replay(req,cap,true);
        if(a.reply!==c.reply)throw Error("inexact "+scen);
        stock+=a.work;grouped+=c.work;afterFence+=c.extraTargets;exact++;
      }
    }
    summary[scen]={stock_records:stock,grouped_records:grouped,prefetched_targets_not_emitted:afterFence};
  }
  return {same_epoch_exact_cases:exact,max_group_targets:maxRun,lanes:summary};
}
console.log(JSON.stringify(main(),null,2));
