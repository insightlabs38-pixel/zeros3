package main

import (
	"container/list"
	"os"
	"strconv"
	"sync"
	"sync/atomic"
)

type ma732Shard struct {
	front atomic.Pointer[nsCacheEntry]
	mu    sync.Mutex
	m     map[nsPageKey]*list.Element
	lru   list.List
	bytes int64
}

// ma732Cache is a sharded, byte-bounded LRU of verified pages.
type ma732Cache struct {
	shards [16]ma732Shard
	limit  int64
}

func newMA732Cache() *ma732Cache {
	limit := int64(nsPageCacheMiB)
	if v, err := strconv.ParseInt(os.Getenv("ZEROS3_NS_PAGE_CACHE_MIB"), 10, 64); err == nil && v >= 0 && v <= 1<<20 {
		limit = v
	}
	return &ma732Cache{limit: limit << 20 / int64(len(ma732Cache{}.shards))}
}

func (c *ma732Cache) shard(k nsPageKey) *ma732Shard {
	h := k.gen*0x9e3779b97f4a7c15 + uint64(k.page)*0xff51afd7ed558ccd
	if k.hist {
		h ^= 0xc4ceb9fe1a85ec53
	}
	return &c.shards[(h>>32)%uint64(len(c.shards))]
}

func (c *ma732Cache) get(k nsPageKey) []byte {
	sh := c.shard(k)
	if e := sh.front.Load(); e != nil && e.key == k {
		return e.data
	}
	sh.mu.Lock()
	defer sh.mu.Unlock()
	if el, ok := sh.m[k]; ok {
		e := el.Value.(*nsCacheEntry)
		if sh.lru.Front() == el {
			if sh.front.Load() != e {
				sh.front.Store(e)
			}
		} else {
			sh.lru.MoveToFront(el)
			if sh.front.Load() != nil {
				sh.front.Store(nil)
			}
		}
		return e.data
	}
	return nil
}

func (c *ma732Cache) put(k nsPageKey, data []byte) {
	if int64(len(data)) > c.limit {
		return
	}
	sh := c.shard(k)
	sh.mu.Lock()
	defer sh.mu.Unlock()
	if sh.m == nil {
		sh.m = map[nsPageKey]*list.Element{}
	}
	if _, ok := sh.m[k]; ok {
		return
	}
	front := &nsCacheEntry{k, data}
	sh.m[k] = sh.lru.PushFront(front)
	sh.bytes += int64(len(data))
	for sh.bytes > c.limit {
		old := sh.lru.Back()
		e := sh.lru.Remove(old).(*nsCacheEntry)
		delete(sh.m, e.key)
		sh.bytes -= int64(len(e.data))
	}
	if sh.front.Load() != nil {
		sh.front.Store(nil)
	}
}
