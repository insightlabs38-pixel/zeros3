/* Hosted JavaScript/Node: a geometry screen, not measured I/O. */
function lr909() {
  const cap=64*1024;
  const summary={cases:0,grouped:0,fewerPieceVisits:0,
    savedCalls:0,savedPieceVisits:0,maxGroupedAllocation:0,byShape:{}};
  const group=frames=>{
    const out=[];
    for (const f of frames) {
      const p=out.at(-1);
      if(p&&p.off+p.n===f.off&&p.n+f.n<=cap){p.n+=f.n;p.members.push(f);}
      else out.push({off:f.off,n:f.n,members:[f]});
    }
    return out;
  };
  const pieceVisits=(a,pieces)=>{
    let calls=0;
    for(const r of a) for(const [start,end] of pieces)
      if(Math.max(start,r.off)<Math.min(end,r.off+r.n)) calls++;
    return calls;
  };
  const pieceLayout=(n,sizes)=>{
    const pieces=[];
    for(let i=0,off=0;off<n;i++){
      const len=sizes[i%sizes.length];pieces.push([off,off+len]);off+=len;
    }
    return pieces;
  };
  const cases=[
    ["continuous",[16000,16000,16000,16000,16000,16000,16000,16000],0],
    ["aligned",[4096,8192,16384,8192,4096,8192,16384,8192],0],
    ["sized",[153,20398,1200,50308,2,64485,81920,512],0],
    ["wide",[84000,92000,20000,65536,42000,2000,50000,4000],0],
    ["gapped",[153,20398,1200,50308,2,64485,81920,512],27]
  ];
  for(const [shape,sizes,gap] of cases) {
    const stats=summary.byShape[shape]={cases:0,savedCalls:0,savedPieceVisits:0,grouped:0};
    for(const shift of [0,1,127,4095,4096,16383,32767,65535]){
      let pos=shift;
      const frames=sizes.map((n,i)=>{const out={off:pos,n,i};pos+=n+gap;return out;});
      for(const geometry of [[4096],[65536],[131072],[3691,65521,44229]]){
        const pieces=pieceLayout(pos,geometry);
        for(let mask=1;mask<256;mask++){
          const src=frames.filter((f,i)=>(mask&(1<<i))!==0);
          const dst=group(src);
          const implicit=[];
          for(const g of dst){
            if (g.n>cap&&g.members.length!==1)throw Error("cap");
            let cursor=g.off;
            for(const f of g.members){
              if(f.off!==cursor||f.n<=0)throw Error("hole/extra I/O");
              cursor+=f.n;implicit.push(f);
            }
            if(cursor!==g.off+g.n)throw Error("range length");
            if(g.members.length>1)summary.maxGroupedAllocation=Math.max(summary.maxGroupedAllocation,g.n);
          }
          if(implicit.length!==src.length||src.some((f,i)=>f!==implicit[i]))throw Error("selection drift");
          const prev=pieceVisits(src,pieces),next=pieceVisits(dst,pieces);
          if(next>prev)throw Error("added piece visits");
          const logical=src.length-dst.length, visits=prev-next;
          summary.cases++;stats.cases++;
          summary.savedCalls+=logical;stats.savedCalls+=logical;
          summary.savedPieceVisits+=visits;stats.savedPieceVisits+=visits;
          if(logical){summary.grouped++;stats.grouped++;}
          if(visits)summary.fewerPieceVisits++;
        }
      }
    }
  }
  return summary;
}
if(typeof module!=="undefined") console.log(JSON.stringify(lr909(),null,2));
