package main

import "testing"

func TestMA2402AdmissionGuards(t *testing.T){
 defer func(){ma2402Mode=0}()
 p:=&rgWinPool{budget:100,used:70,m:map[rgWinKey]*rgWinEnt{
    {kind:'s'}:{cost:20,refs:1},{kind:'p'}:{cost:50},
 }}
 // 40 would evict, 30 fits without any evictions.
 for m,want:=range []bool{false,true,true,true}{
    ma2402Mode=m;if p.ma2402UsePacked(40,30)!=want{t.Fatal("direct avoidance",m,want)}
 }
 // Both require eviction, but the borrowed floor would still fit packed.
 ma2402Mode=2;if p.ma2402UsePacked(60,50){t.Fatal("narrow check allowed eviction")}
 ma2402Mode=3;if !p.ma2402UsePacked(60,50){t.Fatal("floor check missed useful candidate")}
 // Both exceed the cap even with no idle entries left; preserve wide.
 p.m[rgWinKey{kind:'p'}].refs=1
 if p.ma2402UsePacked(60,50){t.Fatal("floor check packed a mandatory oversized pair")}
 // No budget pressure; an adaptive arm should select the existing wide fast path.
 ma2402Mode=2;if p.ma2402UsePacked(20,15){t.Fatal("adaptive packing without pressure")}
 ma2402Mode=3;if p.ma2402UsePacked(20,15){t.Fatal("adaptive packing without pressure")}
}
