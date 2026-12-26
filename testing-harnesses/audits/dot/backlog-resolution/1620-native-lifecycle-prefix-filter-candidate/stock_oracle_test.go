package main

import (
	"slices"
	"strings"
	"time"
)

func stockLifecycleObjectDue1620(rules []*lifecycleRule, key string, size int64, created time.Time) (at time.Time, by *lifecycleRule) {
	for _, r := range rules {
		if t, ok := r.objectDue(created); ok && (by == nil || t.Before(at)) && r.fits(size) && strings.HasPrefix(key, r.prefix) {
			at, by = t, r
		}
	}
	return at, by
}

func stockLifecycleRows1620(rules []*lifecycleRule, key string, rows []*historyVersionEntry, cur *objectEntry, c *lifecycleClock) (picks []lifecyclePick) {
	since := c.now.Add(-operationRetention).UnixMilli()
	held := func(e *historyVersionEntry) bool { // a retry may ask for its receipt
		return operationMarked(e.manifestUUID, since) != operationNone || operationMarked(e.versionID, since) != operationNone
	}
	above := "" // the version that replaced the one looked at
	if cur != nil {
		above = cur.manifestUUID
	}
	kept, left := 0, 0 // versions with content that stay; what S3 clients still see
	var top *historyVersionEntry
	for _, e := range slices.Backward(rows) {
		shown, marker := versionShown(e), versionMarker(e)
		if marker && above == "" { // it is what the key is now
			top, above = e, e.versionID
			continue
		}
		from := e.archivedAt
		if marker {
			from, _ = uuidTime(above)
		}
		if shown {
			above = e.versionID
		}
		var at time.Time
		var by *lifecycleRule
		for _, r := range rules {
			if r.oldDays == 0 || marker && r.sized() || !r.fits(e.size) || !strings.HasPrefix(key, r.prefix) {
				continue
			}
			if t := lifecycleMidnight(from, r.oldDays); kept >= r.newer && (by == nil || t.Before(at)) {
				at, by = t, r
			}
		}
		if by != nil {
			if !at.After(c.now) && !held(e) {
				picks = append(picks, lifecyclePick{e, by})
				continue
			}
			c.at(at)
		}
		if !marker {
			kept++
		}
		if shown {
			left++
		}
	}
	slices.Reverse(picks)
	if top != nil && left == 0 {
		born, _ := uuidTime(top.versionID)
		var at time.Time
		var by *lifecycleRule
		for _, r := range rules {
			if r.sized() || !strings.HasPrefix(key, r.prefix) {
				continue
			}
			t, ok := r.objectDue(born)
			if r.markers {
				t, ok = c.now, true
			}
			if ok && (by == nil || t.Before(at)) {
				at, by = t, r
			}
		}
		if by != nil && !at.After(c.now) && !held(top) {
			picks = append(picks, lifecyclePick{top, by})
		} else if by != nil {
			c.at(at)
		}
	}
	return picks
}
