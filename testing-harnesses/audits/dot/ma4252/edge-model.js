// Independent coordinate parity for an unmodified record vector.
let rnd=11; const next=n=>(rnd=(Math.imul(rnd,1664525)+1013904223)>>>0)%n;
let checked=0,maxVisits=0;
for(const n of [3,127,128,129,8191,16384,65536])for(const cover of [1,2,4,8])for(const clustered of [false,true]){
 let dense=[],words=new Uint32Array(Math.ceil(n/32)),prefix=[],weights=new Uint32Array(n),total=0;
 for(let i=0;i<n;i++){
   weights[i]=i%11===0?0:next(500);
   const live=(clustered?i<Math.floor(n/cover):next(cover)===0);
   if(live){total+=weights[i];dense.push([total,i]);words[i>>>5]|=(1<<(i&31));}
   if(i%128===127)prefix.push(total);
 }
 if(!total)continue;
 const lb=(ar,at,val)=>{let l=0,h=ar.length;while(l<h){let m=(l+h)>>>1;if(val(ar[m])<=at)l=m+1;else h=m;}return l;};
 let ps=[0,total-1,...prefix.flatMap(t=>[t-1,t]).filter(p=>p>=0&&p<total)];
 for(let j=0;j<128;j++)ps.push(next(total));
 for(const at of ps){
   let block=lb(prefix,at,x=>x),pos=block?prefix[block-1]:0,w=block*4,found=-1,visited=0;
   outer:for(let q=w;q<Math.min(w+4,words.length);q++)for(let v=words[q];v;v&=v-1){
      const bit=31-Math.clz32(v&-v);const j=(q<<5)+bit;visited++;
      if((pos+=weights[j])>at){found=j;break outer;}
   }
   if(found!==dense[lb(dense,at,x=>x[0])][1])throw Error(`${n}:${cover}:${at}`);
   checked++;maxVisits=Math.max(maxVisits,visited);
 }
}
console.log(JSON.stringify({checked,maxVisits}));
