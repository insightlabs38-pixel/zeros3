console.log(JSON.stringify((()=>{
function probe(n,at,cutoff){
  let best=0, bestScore=0, score=0, read=0;
  for(let k=1;k<=n;k++){
    read++;
    if(at(k-1)){
      score++;
      if(score>bestScore){best=k;bestScore=score;}
    }else{
      score--;
      if(cutoff&&score+n-k<=bestScore)break;
    }
  }
  return {best,read};
}
let exact=0,total=0,reduced=0;
for(let n=0;n<=16;n++){
 for(let mask=0;mask<(1<<n);mask++){
  const at=(i)=>!!(mask&(1<<i));
  let a=probe(n,at,false),b=probe(n,at,true);
  if(a.best!==b.best)throw Error("oracle "+n+" "+mask);
  exact++;total+=a.read;reduced+=b.read;
 }
}
const N=65536;
const plans={solid:i=>true,disjoint:i=>false,alternating:i=>i%2===0,
  late_win:i=>i>=8192,late_tie:i=>i<N/4||i>=N*3/4,
  divergent_tail:i=>i<N/6||i%269===0};
const shapes={};
for(let [name,at] of Object.entries(plans)){
 let a=probe(N,at,false),b=probe(N,at,true);
 if(a.best!==b.best)throw Error(name);
 shapes[name]={before:a,after:b};
}
return {exhaustive_sequences:exact,stock_checks:total,cutoff_checks:reduced,shapes};
})(),null,2));
