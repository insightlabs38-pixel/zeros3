const output=(()=>{
function feedback(trace, speculative) {
  let hits=0,misses=0,admitted=0,snapHits=0,snapAdmitted=0,snapLooks=0,throttle=0,events=[];
  const step=(type,i)=>{
    if(type==="hit") hits++;
    if(type==="miss") misses++;
    if(type==="admit") admitted++;
    const looks=hits+misses;
    if((type==="admit"?admitted-snapAdmitted>=32:looks-snapLooks>=4096)){
      const dh=hits-snapHits,da=admitted-snapAdmitted;
      snapHits=hits;snapAdmitted=admitted;snapLooks=looks;
      if(da>=16&&dh<2*da&&throttle<6)throttle++;
      else if(throttle>0&&dh>=4*da+16)throttle--;
      events.push({physicalEvent:i,looks,dh,da,throttle});
    }
  };
  trace.forEach((type,i)=>{
    if(type==="prefetched-miss"){
      if(speculative) step("miss",i+1);
      step("miss",i+1);
    }else step(type,i+1);
  });
  return {hits,misses,admitted,throttle,events};
}
const many=(n,x)=>Array(n).fill(x);
const admittedFirst=Array.from({length:16},()=>["prefetched-miss","admit"]).flat();
const traces={
 "admit-led":Array.from({length:128},()=>["prefetched-miss","admit"]).flat(),
 "lookup-burst":[...admittedFirst,...many(2200,"prefetched-miss"),...many(1880,"hit")],
 "lookup-burst-with-recovery":[...admittedFirst,...many(2200,"prefetched-miss"),...many(5200,"hit")],
 "lookup-burst-one-in-three":[...admittedFirst,...Array.from({length:1100},()=>["prefetched-miss","miss","miss"]).flat(),...many(780,"hit")],
 "hot-control":many(4096,"hit")
};
return Object.fromEntries(Object.entries(traces).map(([n,t])=>[n,{original:feedback(t,true),corrected:feedback(t,false)}]));
})();
console.log(JSON.stringify(output,null,2));
