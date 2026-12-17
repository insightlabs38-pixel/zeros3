// Two traversals of immutable submission record lengths vs one.
function cutA(q,c) {
 let bytes=0, visits=0;
 for(let i=0;i<q.length;i++){
  if(i>0&&q[i].head&&bytes>0){
    let b=0;
    for(let j=i;j<q.length&&(j===i||!q[j].head);j++){
      for(const n of q[j].records){b+=n;visits++}
    }
    if(bytes+b>c)return [i,visits];
  }
  for(const n of q[i].records){bytes+=n;visits++}
 }
 return [q.length,visits];
}
function cutB(q,c) {
 let bytes=0,visits=0,i=0;
 while(i<q.length){
  const x=i;let b=0;
  do{for(const n of q[i].records){b+=n;visits++}i++}while(i<q.length&&!q[i].head);
  if(x>0&&bytes>0&&bytes+b>c)return [x,visits];
  bytes+=b;
 }
 return [i,visits];
}
const opts=[[[]],[[0],[0]],[[2,5]],[[3],[],[12]],[[99]],[[0,0,0],[4]],[[12],[0,3],[],[9]]];
let cases=0,less=0,oldVisits=0,newVisits=0;
for(const h of [true,false])for(const x of opts)for(const y of opts)for(const z of opts)for(const k of opts){
 const q=[x,y,z,k].flatMap((sub,j)=>sub.map((rec,i)=>({head:i===0&&(j>0||h),records:rec})));
 for(const c of [1,5,7,12,64,256]){
  const a=cutA(q,c),b=cutB(q,c);if(a[0]!==b[0]||b[1]>a[1])throw Error("changed cut or more scanning");
  cases++;oldVisits+=a[1];newVisits+=b[1];if(b[1]<a[1])less++;
 }
}
console.log(JSON.stringify({cases,less,oldVisits,newVisits}));
