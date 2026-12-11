package main

import (
	"fmt"
	"slices"
	"testing"
	"unsafe"
)

type ma1495Link struct {
	prev, next *ma1495Link
	key        remoteReadIndexKey
}
type ma1495Queue struct {
	front, back *ma1495Link
}

func (q *ma1495Queue) detach(x *ma1495Link) {
	if x.prev == nil {
		q.front = x.next
	} else {
		x.prev.next = x.next
	}
	if x.next == nil {
		q.back = x.prev
	} else {
		x.next.prev = x.prev
	}
	x.prev, x.next = nil, nil
}
func (q *ma1495Queue) push(x *ma1495Link) {
	x.prev = q.back
	if q.back == nil {
		q.front = x
	} else {
		q.back.next = x
	}
	q.back = x
}
func (q *ma1495Queue) touch(x *ma1495Link) {
	if q.back == x {
		return
	}
	q.detach(x)
	q.push(x)
}
func TestMA1495ExactLinkedRecency(t *testing.T) {
	for _, cap := range []int{1, 32, 256, 4096} {
		universe := ma1492Keys(cap + 59)
		for _, shape := range []string{"repeat", "uniform", "rotate", "mixed"} {
			tape := ma1492Tape(shape, universe, 193, 8192)
			order := make([]remoteReadIndexKey, 0, cap)
			indexes := make(map[remoteReadIndexKey]*ma1495Link, cap)
			var q ma1495Queue
			evictions := 0
			for j, k := range tape {
				if x := indexes[k]; x != nil {
					q.touch(x)
					order = ma1492Touch(order, k, 0)
				} else {
					if len(indexes) == cap {
						evictions++
						old := q.front
						if old.key != order[0] {
							t.Fatal("victim changed", cap, shape, j)
						}
						q.detach(old)
						if old.prev != nil || old.next != nil {
							t.Fatal("evicted node retained cache links")
						}
						delete(indexes, old.key)
						order = order[1:]
					}
					x := &ma1495Link{key: k}
					indexes[k] = x
					q.push(x)
					order = append(order, k)
				}
				i := 0
				var last *ma1495Link
				for cur := q.front; cur != nil; cur = cur.next {
					if i >= len(order) || cur.key != order[i] || cur.prev != last || indexes[cur.key] != cur {
						t.Fatal("queue or map mismatch", cap, shape, j, i)
					}
					i++
					last = cur
				}
				if i != len(order) || q.back != last {
					t.Fatal("queue length or last entry differs", cap, shape, j)
				}
			}
			t.Logf("MA1495 exact cap=%d shape=%s count=%d evictions=%d linked_node=%d key_in_order=%d", cap, shape, len(tape), evictions, unsafe.Sizeof(ma1495Link{}), unsafe.Sizeof(remoteReadIndexKey{}))
		}
	}
}
func BenchmarkMA1495WholeHit(b *testing.B) {
	for _, count := range []int{32, 256, 4096} {
		keys := ma1492Keys(count)
		for _, shape := range []string{"repeat", "rotate", "mixed", "uniform"} {
			tape := ma1492Tape(shape, keys, 75, 8192)
			for _, name := range []string{"stock", "tail", "linked"} {
				b.Run(fmt.Sprintf("n%d/%s/%s", count, shape, name), func(b *testing.B) {
					m := make(map[remoteReadIndexKey]*ma1495Link, count)
					order := slices.Clone(keys)
					var q ma1495Queue
					for _, k := range keys {
						x := &ma1495Link{key: k}
						m[k] = x
						q.push(x)
					}
					arm := 0
					if name == "tail" {
						arm = 1
					}
					i := 0
					b.ReportAllocs()
					if name == "linked" {
						for b.Loop() {
							k := tape[i&8191]
							if x := m[k]; x != nil {
								q.touch(x)
							}
							i++
						}
					} else {
						for b.Loop() {
							k := tape[i&8191]
							if m[k] != nil {
								order = ma1492Touch(order, k, arm)
							}
							i++
						}
					}
					if len(order) != count || q.front == nil {
						b.Fatal("empty resident order")
					}
				})
			}
		}
	}
}
