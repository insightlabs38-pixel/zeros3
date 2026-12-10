package main

import (
	"container/list"
	"os"
	"strconv"
	"sync"
)

const nsPageCacheMiB = 32

type nsPageKey struct {
	gen  uint64
	page uint32
	hist bool
}

type nsCacheEntry struct {
	key  nsPageKey
	data []byte
}

type nsPageShard struct {
	mu    sync.Mutex
	m     map[nsPageKey]*list.Element
	lru   list.List
	bytes int64
}

// nsPageCache is a sharded, byte-bounded LRU of verified pages.
type nsPageCache struct {
	shards [16]nsPageShard
	limit  int64
}

func newNSPageCache() *nsPageCache {
	limit := int64(nsPageCacheMiB)
	if v, err := strconv.ParseInt(os.Getenv("ZEROS3_NS_PAGE_CACHE_MIB"), 10, 64); err == nil && v >= 0 && v <= 1<<20 {
		limit = v
	}
	return &nsPageCache{limit: limit << 20 / int64(len(nsPageCache{}.shards))}
}

func (c *nsPageCache) shard(k nsPageKey) *nsPageShard {
	h := k.gen*0x9e3779b97f4a7c15 + uint64(k.page)*0xff51afd7ed558ccd
	if k.hist {
		h ^= 0xc4ceb9fe1a85ec53
	}
	return &c.shards[(h>>32)%uint64(len(c.shards))]
}

func (c *nsPageCache) get(k nsPageKey) []byte {
	sh := c.shard(k)
	sh.mu.Lock()
	defer sh.mu.Unlock()
	if el, ok := sh.m[k]; ok {
		sh.lru.MoveToFront(el)
		return el.Value.(*nsCacheEntry).data
	}
	return nil
}

func (c *nsPageCache) put(k nsPageKey, data []byte) {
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
	sh.m[k] = sh.lru.PushFront(&nsCacheEntry{k, data})
	sh.bytes += int64(len(data))
	for sh.bytes > c.limit {
		old := sh.lru.Back()
		e := sh.lru.Remove(old).(*nsCacheEntry)
		delete(sh.m, e.key)
		sh.bytes -= int64(len(e.data))
	}
}
