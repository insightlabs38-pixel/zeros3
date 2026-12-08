import hashlib,pathlib,sys
data=pathlib.Path(sys.argv[1]).read_bytes()
assert hashlib.sha256(data).hexdigest()=='c91cb6adcb1e4b09956257f31d74c1bc6c9637f5bfa9592c1f716e960783b803'
s=data.decode()
def ch(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b)
ch('type tierResolver struct{ rules [numScopes][]resolvedRule }','''type tierResolver struct {
	rules [numScopes][]resolvedRule
	index620 [numScopes]*tierScopeIndex620
}

type tierBucketIndex620 struct {
	byPrefix map[string]tier
	lengths  []int
}

type tierScopeIndex620 struct {
	fallback tier
	buckets  map[string]*tierBucketIndex620
}

// buildTierScope620 avoids testing unrelated buckets and tests only exact
// substrings at prefix lengths present in this bucket. Policies preserve the
// original byte-prefix comparison, including Unicode strings.
func buildTierScope620(sc rootScope, rules []resolvedRule) *tierScopeIndex620 {
	x := &tierScopeIndex620{fallback: builtinScopeTiers[sc], buckets: make(map[string]*tierBucketIndex620)}
	global := false
	for _, r := range rules {
		if r.bucket == "" {
			if !global {
				x.fallback = r.t
				global = true
			}
			continue
		}
		b := x.buckets[r.bucket]
		if b == nil {
			b = &tierBucketIndex620{byPrefix: make(map[string]tier)}
			x.buckets[r.bucket] = b
		}
		if _, present := b.byPrefix[r.prefix]; present {
			continue
		}
		b.byPrefix[r.prefix] = r.t
		b.lengths = append(b.lengths, len(r.prefix))
	}
	for _, b := range x.buckets {
		slices.Sort(b.lengths)
		b.lengths = slices.Compact(b.lengths)
		slices.Reverse(b.lengths)
	}
	return x
}

func (x *tierScopeIndex620) resolve(bucket, key string) tier {
	if b := x.buckets[bucket]; b != nil {
		for _, n := range b.lengths {
			if n <= len(key) {
				if t, ok := b.byPrefix[key[:n]]; ok {
					return t
				}
			}
		}
	}
	return x.fallback
}''')
ch('''	return rs
}

// resolve applies the most specific matching rule''','''	for sc, rules := range rs.rules {
		if len(rules) > 32 {
			rs.index620[sc] = buildTierScope620(rootScope(sc), rules)
			rs.rules[sc] = nil
		}
	}
	return rs
}

// resolve applies the most specific matching rule''')
ch('''func (rs tierResolver) resolve(scope rootScope, bucket, key string) tier {
	best, bestRank''','''func (rs tierResolver) resolve(scope rootScope, bucket, key string) tier {
	if x := rs.index620[scope]; x != nil {
		return x.resolve(bucket, key)
	}
	best, bestRank''')
pathlib.Path(sys.argv[2]).write_text(s)
