const make = ()=>{
 function rng(x){x^=x<<13;x^=x>>>17;x^=x<<5;return x>>>0}
 let x=0x2fcc6177,checked=0,early=0,oldProbes=0,newProbes=0;
 for(let c=0;c<200000;c++){
  const n=1+(x=rng(x))%12, lv=[];
  let id=0;
  for(let j=0;j<n;j++){
    const k=(x=rng(x))%6,a=[];
    for(let i=0;i<k;i++){
     const tier=(x=rng(x))%3;
     a.push({id:id++,tier,skip:(x=rng(x))%7===0,ok:(x=rng(x))%7!==0});
    }
    a.sort((u,v)=>u.tier-v.tier);lv.push(a);
  }
  const eager=lv.flat().sort((u,v)=>u.tier-v.tier);
  const loose=(x=rng(x))%3===0;
  function outcome(items){const attempts=[];let tried=false;
    for(const o of items){
     if(o.skip)continue;
     if(o.tier>0&&!tried){tried=true;attempts.push("loose");if(loose)return attempts;}
     attempts.push(o.id);if(o.ok)return attempts;
    }
    if(!tried)attempts.push("loose");
    return attempts;
  }
  let touched=0;
  function* lazy(){const rest=[];
   for(const level of lv){touched++;for(const item of level){if(item.tier===0)yield item;else rest.push(item)}}
   rest.sort((u,v)=>u.tier-v.tier);yield*rest;
  }
  if(JSON.stringify(outcome(eager))!==JSON.stringify(outcome(lazy())))throw Error("different fallback ordering");
  checked++; if(touched<n)early++;oldProbes+=n;newProbes+=touched;
 }
 return {checked,early,oldProbes,newProbes};
};
console.log(JSON.stringify(make(),null,2));
