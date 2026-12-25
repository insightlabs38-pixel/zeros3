// Exact finite-field algebra reference, independent of production source.
// Generator is the existing native systematic identity + geometric powers over GF(256).
const exp=new Uint8Array(510),log=new Uint8Array(256)
let v=1
for(let i=0;i<255;i++){exp[i]=exp[i+255]=v;log[v]=i;v<<=1;if(v&256)v^=0x11d}
const mul=(a,b)=>a&&b?exp[log[a]+log[b]]:0
const coef=(k,r,j)=>r<k?+(r===j):exp[(r-k)*(k-1-j)%255]
function invert(a){
  let n=a.length
  const b=a.map((x,i)=>Uint8Array.from([...x,...Array.from({length:n},(_,j)=>+(i===j))]))
  for(let col=0;col<n;col++){
    let p=col;while(p<n&&!b[p][col])p++
    if(p===n)return null
    ;[b[p],b[col]]=[b[col],b[p]]
    let f=exp[255-log[b[col][col]]]
    for(let j=0;j<2*n;j++)b[col][j]=mul(b[col][j],f)
    for(let r=0;r<n;r++)if(r!==col&&b[r][col]){
      f=b[r][col];for(let j=0;j<2*n;j++)b[r][j]^=mul(f,b[col][j])
    }
  }
  return b.map(x=>x.slice(n))
}
function reduced(k,use){
  let known=Array(k).fill(-1),p=[]
  for(let i=0;i<k;i++){if(use[i]<k)known[use[i]]=i;else p.push(i)}
  let missing=[]
  for(let j=0;j<k;j++)if(known[j]<0)missing.push(j)
  let un=invert(p.map(i=>missing.map(j=>coef(k,use[i],j))))
  if(un===null)return null
  let ret=Array.from({length:k},()=>new Uint8Array(k))
  for(let j=0;j<k;j++)if(known[j]>=0)ret[j][known[j]]=1
  for(let a=0;a<missing.length;a++){
    for(let r=0;r<p.length;r++)ret[missing[a]][p[r]]=un[a][r]
    for(let j=0;j<k;j++)if(known[j]>=0){
      let c=0;for(let r=0;r<p.length;r++)c^=mul(un[a][r],coef(k,use[p[r]],j))
      ret[missing[a]][known[j]]=c
    }
  }
  return ret
}
let cases=0,valid=0,counts=Array(5).fill(0)
for(let k=1;k<=16;k++){
  let use=[]
  function visit(start){
    if(use.length===k){
      let a=invert(use.map(r=>Array.from({length:k},(_,j)=>coef(k,r,j)))),b=reduced(k,use)
      if(!a!==!b||a&&a.some((x,i)=>x.some((v,j)=>v!==b[i][j])))throw Error('non-equivalent')
      cases++;if(a)valid++;counts[use.filter(r=>r>=k).length]++;return
    }
    for(let i=start;i<=k+4-(k-use.length);i++){use.push(i);visit(i+1);use.pop()}
  }
  visit(0)
}
console.log(JSON.stringify({cases,equivalent:cases,validInversions:valid,byParityRows:counts,scope:'algebraic reference only; no native performance or adoption claim'}))
