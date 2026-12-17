// Exact tuple membership model; offsets determine seek geometry, not identity alone.
const rows=[];
for(const n of [8,64,512,2048])for(const m of [1,8,Math.floor(n/4),n].filter(x=>x<=n)){
 const all=Array.from({length:n},(_,i)=>({off:101*i,size:101,id:i+100}));
 const queries=[];
 for(let j=0;j<m;j++)queries.push(all[Math.floor(j*n/m)]);
 let linear=0,bs=0,proofScan=n-1;
 for(const q of queries){
  const a=all.find(x=>{linear++;return x.id===q.id&&x.off===q.off&&x.size===q.size});
  let l=0,h=all.length;
  while(l<h){const i=l+((h-l)>>1);bs++;if(all[i].off<q.off)l=i+1;else h=i;}
  const b=all[l];bs++;
  if(!a||!b||b.id!==q.id||b.off!==q.off||b.size!==q.size)throw Error("not exact member");
 }
 rows.push({members:n,requested:m,linear,binaryPlusProofScan:bs+proofScan});
}
console.log(JSON.stringify(rows.filter((x,i,a)=>i===0||JSON.stringify(x)!==JSON.stringify(a[i-1])),null,2));
