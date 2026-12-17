// Payload only; no index trailer, fixed overhead, request, or rewrite cost.
// rho: probability of a common fate; otherwise equal independent marginals.
function expectedLiveFraction(p, fanIn, rho) {
  return rho*p+(1-rho)*(-Math.expm1(fanIn*Math.log1p(-p)));
}
function exhaustive(p,n,rho) {
  let survives=0;
  for(let mask=1;mask<2**n;mask++) {
    let live=0;
    for(let k=0;k<n;k++) live+=(mask>>k)&1;
    survives+=p**live*(1-p)**(n-live);
  }
  return rho*p+(1-rho)*survives;
}
function main(emit) {
  let checked=0;
  for(const p of [0,0.05,0.125,0.5,0.75,1]) for(let n=1;n<=8;n++)
    for(const rho of [0,0.5,0.9,1]) {
      if(Math.abs(expectedLiveFraction(p,n,rho)-exhaustive(p,n,rho))>1e-12)
        throw Error("survivor model mismatch");
      checked++;
    }
  emit("p fan-in shared-fate retained-payload multiplier");
  for(const p of [0.05,0.25,0.75]) for(const n of [1,4,32])
    for(const rho of [0,0.5,0.9,1]) {
      const f=expectedLiveFraction(p,n,rho);
      emit([p,n,rho,f.toFixed(6),(f/p).toFixed(4)].join(" "));
    }
  emit("enumerated_controls="+checked);
}
if(typeof process!=="undefined")main(console.log);
