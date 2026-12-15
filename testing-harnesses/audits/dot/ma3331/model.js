// Exhaustive small-domain model, not a native engine or performance test.
const vectors = [[]];
for (let n = 1; n <= 4; n++) {
  const prev = vectors.filter(a => a.length === n - 1);
  for (const p of prev) for (let digest = 0; digest < 4; digest++)
    vectors.push([...p, digest]);
}
function equal(a, b) {
  return a.length === b.length && a.every((d, i) => d === b[i]);
}
let invertedCases = 0, singletonCases = 0;
for (const kept of vectors) for (const gone of vectors) for (let cur = 0; cur < 4; cur++) {
  const live = new Set([cur, ...kept]);
  const stock = gone.filter(d => d === 0 || !live.has(d));
  const witness = new Map();
  for (const d of gone) if (d !== 0 && d !== cur) witness.set(d, false);
  let pending = witness.size;
  for (const d of kept) {
    if (pending === 0) break;
    if (witness.has(d) && !witness.get(d)) {
      witness.set(d, true); pending--;
    }
  }
  const exact = gone.filter(d => d === 0 || (d !== cur && !witness.get(d)));
  if (!equal(stock, exact)) throw Error("inverted order/membership mismatch");
  invertedCases++;
  if (gone.length === 1) {
    const d = gone[0];
    const direct = d === 0 || (d !== cur && !kept.includes(d)) ? gone : [];
    if (!equal(stock, direct)) throw Error("singleton mismatch");
    singletonCases++;
  }
}
console.log(JSON.stringify({invertedCases, singletonCases}));
