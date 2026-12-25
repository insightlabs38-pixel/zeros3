package main

func c331view(o *rgOpt) ([]rgCopy, int, int64) { return o.copies, 0, int64(cap(o.copies)) * 32 }
