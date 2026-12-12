package main

func ma2004Reset() {
	c := &remoteReadIndexes
	c.Lock()
	c.m, c.order, c.used = map[remoteReadIndexKey]*remoteReadIndex{}, nil, 0
	c.Unlock()
}
