/* Reader allocation geometry only. No timings, no measured Go heap. */
'use strict';
const max = 64 << 20;
function readGeometry(n, declared) {
 if (declared > max) return { refused: true, bufferCapacity: 0, copies: 0 };
 let cap=declared<0 ? 512 : declared+1;
 let committed=0, totalCap=cap, usedChunks=0;
 while (n-committed >= cap && committed+cap <= max) {
   committed+=cap; usedChunks++;
   cap=Math.min(2*cap,max+1-committed);
   totalCap+=cap;
 }
 const refused=n>max;
 const copies=usedChunks!==0&&!refused?n:0;
 return { refused, bufferCapacity: totalCap, copies, totalAllocated:totalCap+copies };
}
for (const n of [128,65536,286169,762296,1143257,31000000,max,max+1]) {
 const a=readGeometry(n,-1), b=readGeometry(n,n);
 if (!b.refused && (b.copies!==0 || a.totalAllocated < b.totalAllocated)) throw Error('bad geometry');
 console.log(JSON.stringify({wireBytes:n,unknown:a,known:b}));
}
