package main
import("fmt";"math")
func main(){
	savings:=-1e9
	boundary:=int64(math.MaxInt64)/1000000001
	for _,b:=range []int64{0,boundary-1,boundary,boundary+1,9<<30,12<<30}{
		mul:=float64(b)*(1-savings)
		fmt.Printf("cdc=%d scaled=%.0f converted=%d\n",b,mul,int64(mul))
	}
}
