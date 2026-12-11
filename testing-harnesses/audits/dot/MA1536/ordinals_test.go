package planner

import(
 "reflect"
 "slices"
 "testing"
)
func TestDuplicateEqualKeyFallback(t *testing.T){
 input,o:=fixture(1024,"same-time",1536)
 input[27]=input[26];input[27].info.path="/another/valid/row"
 a,b:=slices.Clone(input),slices.Clone(input)
 x,y:=planRemoteObjects(a,o),planOrdinal(b,o)
 if !reflect.DeepEqual(x,y)||!reflect.DeepEqual(a,b){t.Fatal("unstable tie ordering changed")}
}
