var ma3636Mode atomic.Uint32

func ma3636RetiringDigests(kept []*historyVersionEntry,gone [][32]byte,cur *objectEntry,mode uint32)[][32]byte {
	if len(gone)==0{return gone}
	z:=[32]byte{}
	result:=gone[:0]
	if mode==2&&len(gone)<=4{
		for _,sha:=range gone{
			if sha==z{result=append(result,sha);continue}
			live:=cur!=nil&&cur.manifestSHA256==sha
			if !live{
				for _,h:=range kept{if h.manifestSHA256==sha{live=true;break}}
			}
			if !live{result=append(result,sha)}
		}
		return result
	}
	if mode!=0&&len(gone)<len(kept){
		seen:=make(map[[32]byte]bool,len(gone))
		for _,sha:=range gone{seen[sha]=false}
		for _,h:=range kept{
			sha:=h.manifestSHA256
			if _,ok:=seen[sha];ok{seen[sha]=true}
		}
		if cur!=nil{if _,ok:=seen[cur.manifestSHA256];ok{seen[cur.manifestSHA256]=true}}
		for _,sha:=range gone{if !seen[sha]||sha==z{result=append(result,sha)}}
		return result
	}
	live:=map[[32]byte]bool{}
	for _,h:=range kept{live[h.manifestSHA256]=true}
	if cur!=nil{live[cur.manifestSHA256]=true}
	for _,sha:=range gone{if !live[sha]||sha==z{result=append(result,sha)}}
	return result
}
