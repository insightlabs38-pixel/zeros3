const PAGE=4096,TARGET=1048576,HEADER=16,round=x=>Math.ceil(x/PAGE)*PAGE;
const vlen=x=>{let n=1;while(x>=128){n++;x=Math.floor(x/128);}return n;};
const shape={
 small:[91,117,244,128],medium:[1600,3100,1024,2800],
 nearpage:[3930,4058,3994,4010],mixed:[128,4096,8192,131072,320,28000]
};
function plan(n, sizes) {
 let group=HEADER, count=0, meta=0, out=0, at=0;
 const batches=[],olds=new Uint32Array(n);let oldTotal=0;
 for(let i=0;i<n;i++){olds[i]=round(sizes[(i*137+i%7)%sizes.length]);oldTotal+=olds[i];}
 while(at<n){
  if(group>=TARGET){out+=round(group+meta+vlen(count)+13+12);group=HEADER;count=0;meta=0;}
  let consumed=0;
  let oldDrop=0;
  while(at<n&&(consumed===0||group+sizes[(at*137+at%7)%sizes.length]+13<=TARGET)){
   const frame=sizes[(at*137+at%7)%sizes.length]+13;
   meta+=33+vlen(group)+vlen(frame);
   group+=frame;
   oldDrop+=olds[at++];count++;consumed++;
  }
  batches.push({at,consumed,oldDrop,next:out+round(group)});
 }
 return {oldTotal,batches,final:out+round(group)};
}
function measure(x,retireLag){
 let old=x.oldTotal,worst=old,visible=0;const q=[];
 for(const b of x.batches) {
  worst=Math.max(worst,old+b.next);
  visible+=b.consumed;
  q.push(b);
  while(q.length>retireLag){
   const z=q.shift();
   if(z.at>visible)throw Error("legacy source retired before durable");
   old-=z.oldDrop;
  }
 }
 for(const b of q) {if(b.at>visible)throw Error("late validation changed visibility");old-=b.oldDrop;}
 if(old!==0)throw Error("orphan accounting");
 return {headroom:worst-x.oldTotal,final:x.final,batches:x.batches.length};
}
const results=[];
for(const [name,sizes] of Object.entries(shape))for(const n of [2048,12288,49152]){
 let x=plan(n,sizes);const buckets=[0,1,2,x.batches.length].map(l=>[l,measure(x,l)]);
 results.push({name,n,old:x.oldTotal,buckets});
}
console.log(JSON.stringify(results));
