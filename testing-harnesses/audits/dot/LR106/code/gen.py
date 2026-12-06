#!/usr/bin/env python3
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a='func (j *Journal) syncFile() error {'
b='''var traceSync106 atomic.Bool
var flushDelay106,markDelay106 atomic.Int64
var flushCalls106,flushNanos106,markCalls106,markNanos106 atomic.Int64

func (j *Journal) syncFile() error {
	if traceSync106.Load()&&j.group!=nil {
		now:=time.Now()
		if delay:=flushDelay106.Load();delay>0{time.Sleep(time.Duration(delay))}
		defer func(){flushCalls106.Add(1);flushNanos106.Add(time.Since(now).Nanoseconds())}()
	}'''
assert s.count(a)==1
s=s.replace(a,b,1)
a='func (j *Journal) advanceWatermark() error {'
b=a+'''
	if traceSync106.Load()&&j.group!=nil&&j.wm!=nil{
		now:=time.Now()
		if delay:=markDelay106.Load();delay>0{time.Sleep(time.Duration(delay))}
		defer func(){markCalls106.Add(1);markNanos106.Add(time.Since(now).Nanoseconds())}()
	}'''
assert s.count(a)==1
sys.stdout.write(s.replace(a,b,1))
