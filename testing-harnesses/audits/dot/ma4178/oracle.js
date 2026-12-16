// Independent abstract hash-head equivalence. No compressed inputs or timings.
let traces=0,events=0,fallbacks=0;
for(const limit of [1,2,3,8])for(let code=0;code<8**5;code++){
  const mask=7,table=Array(8).fill(null),dense=new Uint32Array(16),oracle=new Uint32Array(16);
  let useDense=false;
  function home(key){
    const v=Math.imul(key,0x9e3779b9)>>>0;
    return (v^(v>>>16))>>>0;
  }
  function peek(key) {
    if(useDense)return dense[key];
    for(let n=0;n<limit;n++){
      const p=table[(home(key)+n)&mask];
      if(!p)return 0;
      if(p.key===key)return p.pos;
    }
    return 0;
  }
  for(let i=0;i<9;i++){
    const key=i<5?(code>>(i*3))&7:((code>>(i%5*3))+(i-4)*5)&15;
    if(peek(key)!==oracle[key])throw Error("changed previous head");
    if(!useDense){
      let slot=-1;
      for(let j=0;j<limit;j++){
        const p=(home(key)+j)&mask;
        if(!table[p]||table[p].key===key){slot=p;break;}
      }
      if(slot>=0)table[slot]={key,pos:i+1};
      else{
        for(const e of table)if(e)dense[e.key]=e.pos;
        useDense=true;++fallbacks;
      }
    }
    if(useDense)dense[key]=i+1;
    oracle[key]=i+1;
    for(let key=0;key<16;key++)if(peek(key)!==oracle[key])throw Error("changed head");
    ++events;
  }
  ++traces;
}
console.log(JSON.stringify({traces,events,fallbacks}));
