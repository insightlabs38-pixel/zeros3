package main
import("testing";"fmt")
func TestMA133NativeSkips(t *testing.T){
 t.Setenv("ZEROS3_DF23_DISK","1")
 t.Setenv("ZEROS3_DF22_SET","synthetic")
 t.Setenv("ZEROS3_DF22_NETS","0:0")
 before:=ma133ObservedSkip.Load()
 TestDF23BenchDiskCache(t)
 fmt.Printf("MA133_NATIVE_EXTENT_SKIPS\t%d\n",ma133ObservedSkip.Load()-before)
}
