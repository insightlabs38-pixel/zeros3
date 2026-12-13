(function(){
const ceiling=16<<20, defaultWidth=200, tiny=442, medium=17662, wide=91317;
const cases={
  all_small:Array(2200).fill(tiny),
  all_wide:Array(2200).fill(wide),
  wide_head_then_small:[...Array(201).fill(wide),...Array(1999).fill(tiny)],
  wide_sandwich:[...Array(201).fill(wide),...Array(1798).fill(tiny),...Array(201).fill(wide)],
  alternating:Array.from({length:2200},(_,i)=>i%2?wide:tiny),
  bursty:Array.from({length:3200},(_,i)=>i%800<235?wide:i%5?tiny:medium),
  skew:Array.from({length:2200},(_,i)=>i%29===0?wide:i%11===0?medium:tiny)
};
function walk(name,items,mode){
 let ask=0,rejected=0,ok=0,successWire=0,refusedEncoded=0,width=defaultWidth,streak=0,pos=0;
 while(pos<items.length){
  let n=Math.min(width,items.length-pos);
  if(mode==='oracle')while(n>1&&items.slice(pos,pos+n).reduce((a,b)=>a+b+64,1024)>ceiling)n--;
  ask++;
  let used=1024+64*n, data=0,max=0,acceptedPrefix=0;
  for(let i=0;i<n;i++){
   const x=items[pos+i]; data+=x;used+=x; max=Math.max(max,x);
   if(used>ceiling)break;
   acceptedPrefix++;
  }
  if(used>ceiling){
   if(n===1)throw Error("individual descriptor must fit");
   refusedEncoded+=data;
   rejected++;width=mode.startsWith("hint")?Math.min(n-1,Math.max(1,acceptedPrefix)):Math.floor(n/2);streak=0;continue;
  }
  successWire+=data;ok++;pos+=n;
  if(mode==='freeze'||mode==='oracle'||mode==='hint')continue;
  if(used<=ceiling/4&&n===width)streak++;
  else streak=0;
  if(streak>=2){
   if(mode==='gradual'||mode==='hint-gradual')width=Math.min(defaultWidth,width+Math.max(1,width>>2));
   if(mode==='estimated')width=Math.max(width,Math.min(defaultWidth,Math.floor((ceiling/2-1024)/(max+64))));
   streak=0;
  }
 }
 const oracleBytes=items.reduce((a,b)=>a+b,0);
 if(successWire!==oracleBytes)throw Error("ordering or byte ledger mismatch");
 return {name,mode,ask,rejected,ok,successWire,refusedEncoded};
}
const stats=Object.entries(cases).flatMap(([name,items])=>["freeze","gradual","estimated","hint","hint-gradual","oracle"].map(mode=>walk(name,items,mode)));
if(typeof globalThis.print==='function')stats.forEach(x=>globalThis.print(JSON.stringify(x)));
else if(typeof console!=='undefined')stats.forEach(x=>console.log(JSON.stringify(x)));
return stats;
})()
