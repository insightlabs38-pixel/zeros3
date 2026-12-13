const max=16<<20, n=200, projected=444;
const scenarios=[{name:'cmake',body:17662},{name:'wide',body:91317}];
const lanes=[0,0.25,0.50,0.75,0.9,0.99,1];
function fit(size) {return Math.max(1,Math.floor((max-1024)/(size+64)));}
for(const {name,body} of scenarios)for(const equal of lanes){
 const changed=Math.round(n*(1-equal));
 const fullBody=n*body, projectedBody=n*projected+changed*body;
 const plainRequests=Math.ceil(n/fit(body));
 const splitRequests=Math.ceil(n/fit(projected))+Math.ceil(changed/fit(body));
 const saved=fullBody-projectedBody;
 const delta=splitRequests-plainRequests;
 // A lower-bound network-only comparison; durations ignore queue overlap,
 // repeated rejected serialization, handshakes, CPU, and storage.
 console.log(JSON.stringify({name,equal,changed,plainRequests,splitRequests,fullBody,projectedBody,saved,
    extraRequestPhases:delta,
    maxAddedRttMsAt100Mbit:delta>0&&saved>0?(saved/12500000*1000/delta):null,
    maxAddedRttMsAt1Gbit:delta>0&&saved>0?(saved/125000000*1000/delta):null}));
}
