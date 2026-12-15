const model=function () {
  const Mi=1<<20, Ki=1<<10;
  const raw=(o)=>({k:"raw",p:0,o,t:1+Math.ceil(o/(256*Ki))});
  const def=(p,o,t)=>({k:"def",p,o,t});
  const sto=(n)=>({k:"stored",p:n,o:n,t:1+Math.ceil(n/(256*Ki))});
  const scenes={
    metadata:Array.from({length:128},(_,i)=>[raw((9+i%7)*Ki),def(24*Ki,3*Ki,5+i%3)]).flat().concat(raw(710*Ki)),
    wideRaw:Array.from({length:48},(_,i)=>[raw((i%4===0?880:2)*Ki),def(4*Ki,3*Ki,5+i%3)]).flat(),
    storedBulk:[raw(2*Ki),sto(19*Mi),raw(4*Ki),...Array.from({length:24},()=>[def(100*Ki,26*Ki,9),raw(1*Ki)]).flat()],
    heldFirst:[def(11*Mi,8*Mi,650),...Array.from({length:48},()=>[raw(2*Ki),def(97*Ki,94*Ki,7)]).flat()],
    small:[raw(1300),def(4*Ki,800,3),raw(310)],
  };
  function model(trace,mode,outCap) {
    const serial=trace.length<8;
    const alias=mode!==0, emit=[], groups=[], plainCap=16*Mi;
    let peak=0, scratch=0, jobs=0, clock=0;
    for(let i=0;i<trace.length;){
      let j=i,p=0,o=0;
      for(;j<trace.length;j++){
        const s=trace[j], res=s.k==="raw"&&(alias||serial)?0:s.o;
        if(j>i&&(serial||j-i>=256||p+s.p>=plainCap||o+res>outCap))break;
        p+=s.p;o+=res;
      }
      peak=Math.max(peak,o);
      const lanes=Array(serial?1:4).fill(0);let ng=0;
      for(let k=i;k<j;k++){
        const s=trace[k];if(!serial&&(mode!==2||s.k!=="raw"))ng++;
        const dt=!serial&&mode===2&&s.k==="raw"?0:s.t;
        let q=lanes.indexOf(Math.min(...lanes));lanes[q]+=dt;
        const sig=((s.o*2654435761)^(k*955095077))>>>0;
        emit.push([k,s.o,sig]);
      }
      jobs+=ng;clock+=Math.max(...lanes);scratch+=o;
      groups.push([j-i,p,o,ng]);i=j;
    }
    return {peak,bufferedTotal:scratch,jobs,syntheticTicks:clock,groups,emit};
  }
  function demand(trace) { return trace.map((s,i)=>[i,s.o,((s.o*2654435761)^(i*955095077))>>>0]); }
  const result={};
  for(const [name,t] of Object.entries(scenes)){
    const tuples=[[0,Infinity],[1,Infinity],[2,Infinity],[2,8*Mi],[2,2*Mi]];
    let exactChecks=0;const rows=[];
    for(const [m,cap] of tuples){
      const a=model(t,m,cap);
      const body=demand(t);
      for(const error of [-1,0,1,Math.floor(t.length/2),t.length-1]){
        const n=error<0?t.length:error;
        if(JSON.stringify(a.emit.slice(0,n))!==JSON.stringify(body.slice(0,n)))throw Error(name+" write order");
        exactChecks++;
      }
      if(cap!==Infinity&&a.groups.some(([cnt,p,o])=>cnt>1&&o>cap))throw Error("cap overshoot");
      const {groups,emit,...metrics}=a;
      rows.push({arm:m,byteCap:cap===Infinity?null:cap,...metrics,batches:groups.length,oversizeSingletons:groups.filter(([cnt,p,o])=>cnt===1&&o>cap).length});
    }
    result[name]={n:t.length,exactChecks,rows};
  }
  return result;
};
console.log(JSON.stringify(model(), null, 2));
