(() => {
const cases=[
 [['put','C'],['get','A'],['get','B']],
 [['put','C'],['get','B'],['get','C']],
 [['put','C'],['put','D'],['get','A']],
 [['get','B'],['get','A'],['get','B']],
 [['get','A'],['get','B'],['put','B']],
 [['get','B0'],['get','B1'],['put','B1']],
 [['put','B1'],['get','A1'],['get','B0']],
 [['get','A0'],['put','A1'],['get','A1']],
];
const merge=(l,op,k)=>{
 const i=l.indexOf(k),old=i>=0,n=[...l];
 if(op==='get'&&!old)return [n,null];
 if(op==='put'&&old)return [n,null];
 if(old)n.splice(i,1);
 n.unshift(k); n.splice(2);
 return [n,op==='get'?k:null];
};
function linear(s, ops, initial){
 function dfs(order, lru, used){
  if(order.length===ops.length)return lru.join(',')===s.rows.join(',');
  for(let i=0;i<ops.length;i++){
   if(used&(1<<i))continue;
   if(ops.some((_,j)=>!(used&(1<<j))&&s.done[j]<s.start[i]))continue;
   const [l,r]=merge(lru, ...ops[i]);
   if(r===s.result[i]&&dfs([...order,i],l,used|1<<i))return true;
  }
  return false;
 }
 return dfs([], initial, 0);
}
const fresh=(initial,lazy,hot)=>({rows:initial,front:lazy&&!hot?null:initial[0], lock:-1, phase:[0,0,0],start:[0,0,0],done:[0,0,0],result:[null,null,null],next:initial[0]});
let histories=0, steps=0, raced=0;
for(let c=0;c<cases.length;c++){
 const ops=cases[c],initial=c<5?['A','B']:['A0','B0'];
 for(const lazy of [false,true]) for(const hot of lazy?[false,true]:[true]){
 function dfs(s,t){
  if(s.phase.every(x=>x===7)){
   histories++;
   if(!linear(s,ops,initial))throw Error(JSON.stringify({c,lazy,hot,s}));
   return;
  }
  for(let i=0;i<3;i++){
   const p=s.phase[i]; if(p===7||(p===2&&s.lock!==-1))continue;
   const a={...s,phase:[...s.phase],start:[...s.start],done:[...s.done],result:[...s.result]};
   const [op,k]=ops[i]; steps++;
   if(p===0){a.start[i]=t;a.phase[i]=op==='get'?1:2;}
   if(p===1){if(a.front===k){if(a.lock!==-1)raced++;a.result[i]=k;a.phase[i]=6;}else a.phase[i]=2;}
   if(p===2){a.lock=i;a.phase[i]=3;}
   if(p===3){
    const old=a.rows[0],oldRows=a.rows;
    [a.rows,a.result[i]]=merge(a.rows,...ops[i]);
    const changed=old!==a.rows[0];
    if(lazy)a.next=changed?null:((op==='get'&&k===old)?old:a.front);
    else a.next=changed?a.rows[0]:a.front;
    a.phase[i]=4;
   }
   if(p===4){a.front=a.next;a.phase[i]=5;}
   if(p===5){a.lock=-1;a.phase[i]=6;}
   if(p===6){a.done[i]=t;a.phase[i]=7;}
   dfs(a,t+1);
  }
 }
 dfs(fresh(initial,lazy,hot),1);
 }
}
return {histories,steps,raced};
})()
