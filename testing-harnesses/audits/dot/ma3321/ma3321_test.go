package main

import (
    "testing"
)

func TestMA3321NilMemoCheckpoint(t *testing.T){
    TestDF100PruneCheckpoint(t)
    t.Log("MA3321 exact checkpoint row membership and cut behavior")
}
func TestMA3321ResidentMemo(t *testing.T){
    TestDF48MemoForgetsPrunedVersions(t)
    t.Log("MA3321 exact populated memo forgets pruned closures")
}
