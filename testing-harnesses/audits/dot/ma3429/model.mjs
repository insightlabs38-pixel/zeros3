function readOracle(){
 let checks=0;
 function run(units,file,bad,mode,limit=7){
   const read=(off,end)=>bad.some(x=>x>=off&&x<end) ? null:file.slice(off,end);
   let win=[],at=-1,allowed=mode,fail=0;
   for(let i=0;i<units.length;i++){
     const {off,end,tag}=units[i];
     if(end>file.length)return ["missing",i,fail];
     if(allowed&&(at<0||off<at||end>at+win.length)){
       let edge=end;
       for(let j=i+1;j<units.length;j++){
          const u=units[j];if(u.off!==edge||u.end>file.length||u.end-off>limit)break;edge=u.end;
       }
       at=-1;
       if(edge>end){
         const got=read(off,edge);
         if(got===null){allowed=false;fail++}
         else{win=got;at=off}
       }
     }
     const got=at>=0&&off>=at&&end<=at+win.length?win.slice(off-at,end-at):read(off,end);
     if(got===null)return ["read-error",i,fail];
     if(got.some(x=>x!==tag))return ["mismatch",i,fail];
   }
   return ["matched",units.length,fail];
 }
 for(let m=0;m<32;m++)for(let lens=0;lens<32;lens++){
    let off=0;const units=[],original=[];
    for(let i=0;i<5;i++){
      if(m>>i&1){original.push(-1);off++}
      const n=1+(lens>>i&1);units.push({off,end:off+n,tag:i+1});off+=n;
      for(let j=0;j<n;j++)original.push(i+1)
    }
    for(let turn=-1;turn<off;turn++){
      const data=original.slice();if(turn>=0)data[turn]=127;
      for(const bad of [[],[0],[off-1],[Math.floor(off/2)]]){
       for(const f of [data,data.slice(0,-1)]){
        const a=run(units,f,bad,false),b=run(units,f,bad,true);checks++;
        if(a[0]!==b[0]||a[1]!==b[1]||b[2]>1)throw Error(JSON.stringify({a,b,units,f,bad}))
       }
      }
    }
 }
 return checks;
}
const checks=readOracle();
if(checks!==90112)throw Error(String(checks));
console.log(checks);
