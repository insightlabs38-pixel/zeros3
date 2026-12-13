import json
state=0x27cf9601
page=16384
def rnd():
    global state
    state^=(state<<13)&0xffffffff
    state^=state>>17
    state^=(state<<5)&0xffffffff
    return state
def partition(base,total,win,aligned,header,body_end):
    present=set()
    pos,count,cuts=0,0,0
    while pos<total:
        left=total-pos
        amount=min(win,left)
        tail=(base+pos+amount)%page
        slack=(win-left%win)%win
        if aligned and amount>0 and left>win and win%page==0 and tail<=slack:
            cuts+=bool(tail)
            amount-=tail
        assert 0<amount<=win and pos+amount<=total
        a=base+max(pos,header)
        b=base+min(pos+amount,body_end)
        present.update(range((a+page-1)//page,b//page))
        pos+=amount
        count+=1
    return count,present,cuts
activated=extra=0
for _ in range(16000):
    base=rnd()%1000000
    win=page*(1+rnd()%96)
    total=1+rnd()%(win*7)
    header=min(total,24+rnd()%96)
    body_end=max(header,total-rnd()%min(page,total))
    n,old,_=partition(base,total,win,False,header,body_end)
    m,new,cuts=partition(base,total,win,True,header,body_end)
    assert n==m==(total+win-1)//win
    assert old<=new
    activated+=bool(cuts)
    extra+=len(new)-len(old)
print(json.dumps({"cases":16000,"activated":activated,"extra_fully_seedable_pages":extra}))
