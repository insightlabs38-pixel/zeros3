package main

import (
 "fmt"
 "os"
 "reflect"
 "strings"
 "testing"
)

func TestMA4594RegistryRefusalBeforeIntent(t *testing.T){
 root:=t.TempDir()
 g:=&remoteRegistry{Format:remoteRegistryVersion,Repository:strings.Repeat("a",32),StoreID:"local-guard-fixture",
  Bucket:"remote",Generation:2,Prev:strings.Repeat("9",64),OwnerEpoch:1,Instance:strings.Repeat("b",32),
  Roots:make([]remoteRootRef,64000),Released:[]remoteReleased{}}
 h:=strings.Repeat("c",64)
 for i:=range g.Roots{
  g.Roots[i]=remoteRootRef{ID:fmt.Sprintf("20261216-120000-%016x",i),ManifestSHA256:h,ManifestBytes:180,
   InventorySHA256:h,Objects:1,ObjectBytes:30,Created:"2026-12-16T12:00:00Z",Source:"store"}
 }
 if e:=g.validate();e!=nil{t.Fatal("legitimate in-memory roster",e)}
 m:=remoteManaged{Format:remoteManagedVersion,Role:remoteRoleOwner,
  Repository:g.Repository,StoreID:g.StoreID,Bucket:g.Bucket,OwnerEpoch:1,Generation:1,RegistrySHA:g.Prev}
 before:=m
 // A length refusal precedes any local write or transport. There is deliberately no backend.
 e:=commitRegistry(t.Context(),root,nil,&m,g,"unused-in-this-guard-test")
 if e==nil||!strings.Contains(e.Error(),"read-back limit")||!reflect.DeepEqual(m,before){
  t.Fatal("registry guard did not refuse before intent",e)
 }
 names,e:=os.ReadDir(root)
 if e!=nil||len(names)!=0{t.Fatal("owner intent touched disk after capacity refusal",names,e)}
}
