package main
import ("fmt";"testing")
func TestMA3207PointClosureWithoutInventory(t *testing.T){
 authEachLayout(t,func(t *testing.T){
  // These upstream fixtures exercise body-only Copy+Restore and a
  // physically absent dependency under the two actual authority layouts.
  authCopyAndRestoreOfBodyOnlyContent(t)
  t.Logf("MA3207 exact point copy and restore layout=%s",fmt.Sprint(t.Name()))
 })
}
