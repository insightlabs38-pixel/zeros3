package main
import("syscall";"testing";"time")
func ma483CPU(t testing.TB) time.Duration{t.Helper();var u syscall.Rusage;if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&u);e!=nil{t.Fatal(e)};return time.Duration(u.Utime.Nano()+u.Stime.Nano())}
