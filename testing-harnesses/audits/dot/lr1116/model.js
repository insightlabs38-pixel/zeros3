// Algebraic model only. In production, verify the entire returned unit
// with the existing authenticated SHA, not with the oracle below.
const n=8,width=1024;
const data=Array.from({length:n},(_,i)=>Uint8Array.from({length:width},(_,j)=>(i*17+j*7+(j>>3)*i)&255));
const parity=Uint8Array.from({length:width},(_,j)=>data.reduce((s,x)=>s^x[j],0));
const cases=[
 ["crossMember",[[0,1000,1024]],[[0,1000,1024],[1,0,36]]],
 ["disjointLosses",[[0,100,180],[1,400,440]],[[0,100,180],[1,400,440]]],
 ["collidingLosses",[[0,100,180],[1,140,220]],[[0,100,180],[1,140,220]]],
 ["collisionOutsideDemand",[[0,100,180],[1,140,220]],[[0,100,140],[1,180,220]]]
];
const rows=[];
for(const [name,losses,targets] of cases) {
 const missing=(i,j)=>losses.some(([m,a,b])=>m===i&&a<=j&&j<b);
 let complete=true,recovered=0,unrecoverable=0,helperBytes=0,healthyBytes=0;
 for(const [i,a,b] of targets)for(let j=a;j<b;j++){
  if(!missing(i,j)){healthyBytes++;continue;}
  let unknown=0,x=parity[j];
  for(let peer=0;peer<n;peer++){
   if(missing(peer,j))unknown++;
   else x^=data[peer][j];
  }
  if(unknown!==1){complete=false;unrecoverable++;continue;}
  if(x!==data[i][j])throw Error("bad XOR geometry");
  recovered++;helperBytes+=n;
 }
 rows.push({name,complete,recovered,unrecoverable,helperBytes,healthyBytes});
}
console.log(JSON.stringify(rows,null,2));
