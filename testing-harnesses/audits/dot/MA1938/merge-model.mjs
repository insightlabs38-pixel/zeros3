const merge = (a,b,limit)=>{let i=a.length,j=b.length,w=limit;const tmp=new Uint32Array(limit);while(w>0&&(i>0||j>0)){let x;if(j===0||(i>0&&a[i-1]>b[j-1]))x=a[--i];else if(i===0||b[j-1]>a[i-1])x=b[--j];else{x=a[--i];--j;}tmp[--w]=x;}return Array.from(tmp.slice(w))};
let cases = 0;
for (let am=0; am<256; am++) for (let bm=0; bm<256; bm++) for (let k=1; k<10; k++) {
  const a=Array.from({length:8},(_,i)=>i+1).filter((_,i)=>(am>>i)&1);
  const b=Array.from({length:8},(_,i)=>i+1).filter((_,i)=>(bm>>i)&1);
  const expected=[...new Set([...a,...b])].sort((x,y)=>x-y).slice(-k);
  if(String(merge(a,b,k))!==String(expected)) throw new Error([am,bm,k].join(' '));
  cases++;
}
console.log(JSON.stringify({exhaustiveCases:cases}));
