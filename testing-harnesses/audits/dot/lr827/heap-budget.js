const u=n=>{let k=1;while(n>=128){n=Math.floor(n/128);k++;}return k;};
const payload=q=>39+u(128*q)+1+1+1+u(q)+34*q+4;
const out=[];
for(const q of [1,97])for(const n of [512,2048,4096,12288]){
 const body=payload(q);const stored=n*(body+13+24);
 const split=2*1048576+72*n;
 out.push({pieces:q,records:n,payloadBytes:body,stockFrameVectorEstimate:stored,descriptorPlusTwoBatchesEstimate:split,secondPassBodyBytes:n*body,secondPassOpens:n,worthTesting:stored>2*split});
}
console.log(JSON.stringify(out));
