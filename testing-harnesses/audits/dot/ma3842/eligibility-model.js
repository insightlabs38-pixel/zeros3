console.log(JSON.stringify((() => {
let seed=3842n;
function rng(n){seed=(seed*1664525n+1013904223n)&0xffffffffn;return Number(seed%BigInt(n));}
function check(rows,off,end,early){
 let pos=0n, steps=0;
 for(const {n,stored} of rows) {
  if (early && pos>=end) break;
  steps++;
  if(pos<end && pos+n>off && !stored)return [false,steps];
  pos+=n;
 }
 return [true,steps];
}
let cases=0,ties=0,saved=0,largest=0;
for(let i=0;i<4096;i++){
 const wide=i%257===0;
 const rows=Array.from({length:1+rng(96)},(_,j)=>({n:wide&&j===1?(1n<<62n):BigInt(rng(2048)),stored:rng(7)!==0}));
 const total=rows.reduce((a,x)=>a+x.n,0n);
 if(total>(1n<<63n)-1n)throw Error('invalid fixture span');
 const edges=[0n,total];
 let p=0n;for(const x of rows){p+=x.n;edges.push(p);}
 for(let j=0;j<32;j++){
  let a=edges[rng(edges.length)],b=edges[rng(edges.length)];
  if(a>b)[a,b]=[b,a];
  if(j%3===1&&a<b)b-=1n;
  if(j%3===2&&a<b)a+=1n;
  const x=check(rows,a,b,false),y=check(rows,a,b,true);
  if(x[0]!==y[0]||x[1]<y[1])throw Error('eligibility differs');
  cases++;if(x[1]===y[1])ties++;saved+=x[1]-y[1];largest=Math.max(largest,x[1]-y[1]);
 }
}
return {cases,ties,saved,largest};
})()));
