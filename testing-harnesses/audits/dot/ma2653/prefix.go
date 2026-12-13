package main

import "bytes"

// Experiment, with a narrow precondition: control was just rendered by
// encoding/json as the native commit envelope, with items last. Do not
// use this as a parser or validator for received JSON.
func ma2653FittingPrefix(control []byte, limit int) int {
	tag:=[]byte(`"items":[`)
	i:=bytes.Index(control,tag)
	if i<0 || len(control)<2 || control[len(control)-2]!=']' || control[len(control)-1]!='}' {return 0}
	start:=i+len(tag)
	depth, count:=0,0
	quoted,escaped:=false,false
	for i=start;i<len(control)-2;i++{
		if i+3>limit {break}
		c:=control[i]
		if quoted{
			if escaped{escaped=false;continue}
			if c=='\\'{escaped=true;continue}
			if c=='"'{quoted=false}
			continue
		}
		switch c{
		case '"': quoted=true
		case '{','[': depth++
		case '}',']':
			depth--
			if depth==0 && c=='}'{
				// Include the closing ]} of the shortened prefix.
				if i+3<=limit {count++}
			}
		}
	}
	return count
}
