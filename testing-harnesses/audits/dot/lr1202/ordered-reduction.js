// LR1202. Model of ordered reduction after bounded Info fanout; NOT VFS timings.
const ops = [ ["file",1], ["file",5], ["missing-info"], ["io-error"], ["dir"], ["missing-walk"] ];
function reduce(list, batch){
    let bytes=0,count=0;
    const trace=[], pending=[];
    function flush(){
        for(let i=0;i<pending.length;i++){
            const [type,n,k]=pending[i];
            if(type==="missing-info") return "stop-success";
            if(type==="io-error") return "fail@"+k;
            bytes+=n; count++; trace.push(k);
        }
        pending.length=0;
        return "";
    }
    let status="";
    for(let i=0;i<list.length;i++){
        const [kind,n]=list[i];
        if(kind==="dir"||kind==="missing-walk"){
            status=flush();
        }else{
            pending.push([kind,n,i]);
            if(pending.length===batch)status=flush();
        }
        if(status)break;
    }
    if(!status)status=flush();
    if(status.startsWith("fail"))return {status};
    return {status,bytes,count,trace};
}
const eq=(a,b)=>JSON.stringify(a)===JSON.stringify(b);
let cases=0;
for(let n=0;n<=7;n++)for(let i=0;i<6**n;i++){
    const x=[];let k=i;for(let j=0;j<n;j++){x.push(ops[k%6]);k=Math.floor(k/6)}
    const one=reduce(x,1);
    for(const b of [2,3,5,128]){
        if(!eq(one,reduce(x,b)))throw Error("lexical error, totals or callbacks changed in model");
        cases++;
    }
}
console.log(JSON.stringify({cases,disagreements:0}));
