function lr913() {
 const row=5,result={};
 const patterns={
   young:Array(192).fill(0),
   early:Array(192).fill(1),
   late:Array(192).fill(5),
   cluster:Array.from({length:192},(_,i)=>i<48?5:0),
   dispersed:Array.from({length:192},(_,i)=>i%4===0?5:0),
   reversal:Array.from({length:192},(_,i)=>i<144?5:0),
   mostlyEarly:Array.from({length:192},(_,i)=>i<144?1:0),
   alternatingLate:Array.from({length:192},(_,i)=>i%2===0?5:0),
   alternatingEarly:Array.from({length:192},(_,i)=>i%2===0?1:0),
   scatteredLate:Array.from({length:192},(_,i)=>i%4!==3?5:0),
 };
 function simulate(events,policy) {
   let decoded=0,checked=0,duplicated=0,streak=0,cooldown=0;
   let protectedRows=0,paused=0;
   for(const e of events) {
     if(policy==="stock"||((policy==="adaptive"||policy==="weighted")&&cooldown>0)){
       if(cooldown>0){cooldown--;paused++;}
       decoded+=row;
       continue;
     }
     checked+=e||row;
     if(!e){protectedRows++;streak=0;continue;}
     decoded+=row;duplicated+=e;
     if(policy==="weighted"){
       streak+=e;
       if(streak>=12)cooldown=16;
     } else if(e>Math.max(2,Math.floor(row/2))){
       streak++;
       if(policy==="adaptive"&&streak>=3)cooldown=16;
     } else streak=0;
   }
   return {parsedEntries:decoded+checked,materializedEntries:decoded,duplicatedChecks:duplicated,protectedRows,paused};
 }
 for(const [name,events] of Object.entries(patterns)){
   result[name]=Object.fromEntries(["stock","eager","adaptive","weighted"].map(p=>[p,simulate(events,p)]));
   const {stock,eager,adaptive,weighted}=result[name];
   for(const r of [stock,eager,adaptive,weighted])if(r.parsedEntries!==stock.parsedEntries+r.duplicatedChecks)throw Error("work conservation");
 }
 return result;
}
if(typeof module!=="undefined")console.log(JSON.stringify(lr913(),null,2));
