package main
import "hash/crc32"
var poly=crc32.MakeTable(crc32.Castagnoli)
var sink uint32
var sample [56]byte
//go:noinline
func libraryChecksum(p *[56]byte)uint32 {
 var a [56]byte
 a=*p
 return crc32.Checksum(a[:52],poly)
}
//go:noinline
func tableChecksum(p *[56]byte)uint32 {
 var a [56]byte
 a=*p
 c:=^uint32(0)
 for _,x:=range a[:52]{c=c>>8^poly[byte(c)^x]}
 return ^c
}
func main(){sink=libraryChecksum(&sample)+tableChecksum(&sample)}
