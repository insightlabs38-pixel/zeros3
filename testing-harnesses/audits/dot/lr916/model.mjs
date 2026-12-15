// LR916: numerical timing envelope, milliseconds; not engine timings.
function plan(w,p,Q,waves,shared=false){
 const {scan,describe,match,upload,commit}=p;
 let sd=0,nd=0,td=0, firstUpload=null,firstCommit=null;
 const finished=[];
 for(let j=0;j<w;j++){
   sd=Math.max(sd,j>=3?finished[j-3]:0)+scan;
   let n=Math.max(sd,nd)+describe,t=td;
   const work=Array.from({length:waves},(_,i)=>upload[j%upload.length][i]);
   if(!Q){
     n+=match*waves;
     t=Math.max(n,t);
     const service=work.reduce((a,b)=>a+b,0);
     if(service) firstUpload??=t;
     t+=service;
   }else{
     const starts=[];
     for(const u of work){
       if(u && starts.length>=Q)n=Math.max(n,starts[starts.length-Q]);
       // Stress scenario: a slow upload already on the same physical lane
       // prevents the next negotiate from receiving service until it clears.
       n=(shared?Math.max(n,t):n)+match;
       if(!u)continue;
       t=Math.max(t,n);
       firstUpload??=t;
       starts.push(t);
       t+=u;
     }
     t=Math.max(n,t);
   }
   nd=n;td=t+commit;firstCommit??=td;finished.push(td);
 }
 return {firstUpload,firstCommit,total:td};
}
const profiles={
 warm:{scan:8,describe:2,match:3,upload:[[0,0,0,0]],commit:4},
 mixed:{scan:8,describe:2,match:3,upload:[[4,0,0,4],[0,0,0,0]],commit:4},
 coldLan:{scan:8,describe:2,match:3,upload:[[9,9,9,9]],commit:4},
 coldRtt:{scan:8,describe:22,match:24,upload:[[38,38,38,38]],commit:27},
 burstyLast:{scan:8,describe:22,match:24,upload:[[0,0,0,68]],commit:27},
 burstyFirst:{scan:8,describe:22,match:24,upload:[[68,0,0,0]],commit:27}
};
const rows=[];
for(const [name,p] of Object.entries(profiles)){
 for(const n of [1,10,50]){
   const stock=plan(n,p,0,4), split=plan(n,p,2,4), stress=plan(n,p,2,4,true);
   if(name==="warm"&&split.total!==stock.total)throw new Error("warm control");
   if(n===1&&name==="burstyLast"&&split.firstCommit!==stock.firstCommit)throw new Error("last-wave control");
   rows.push([name,n,stock.firstUpload,split.firstUpload,stock.firstCommit,split.firstCommit,stock.total,split.total,stress.total]);
 }
}
const result={inputs:profiles,columns:["case","windows","stockFirstUpload","splitFirstUpload","stockFirstCommit","splitFirstCommit","stockTime","splitTime","splitSharedLaneStress"],rows};

console.log(JSON.stringify(result,null,2));
