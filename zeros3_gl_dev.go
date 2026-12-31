package main

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// =============================================================================
// 16zs4. Lifecycle rules of generations: volumes, trees and record collections, with plans that say what stays and why (DF241)
//
// Objects have had rules since DF203: S3's, carried out by the server at midnights. A generation of a volume, a file tree or a
// record collection could only be ended by count, one root at a time (`retain -keep N`), by whoever remembered to, and
// nobody could tell before what that would free or what it would leave behind: captures, capsules, derivations, branch bases,
// pools and views keep generations, and retention passed over them without a word.
//
// Rules. A file of the store, GENERATION_RULES.json, written durably as the tier policy is; no root, frame or record holds
// it, so older builds see a store without rules and keep everything. A rule selects roots by kind (volume, tree, records),
// by an owner's name (section 16zn) or by one ID; of the rules that select a root the most specific is its rule: an ID before an
// owner with a kind, before an owner, before a kind, before all. Capture series (section 16zj) are not selected, since a
// capture is ended with what was made for it by `capture prune`, nor are owners' records. A rule says:
//
//	noncurrent_days   a generation ends at the midnight UTC after this many days have passed since the next one was published,
//	                  as S3's NoncurrentDays count from what replaced a version
//	newer_noncurrent  of the older generations, the newest so many stay whatever their age (NewerNoncurrentVersions)
//
// The newest generation of a root never ends by a rule. A rule only ends: whatever keeps a generation keeps it, and the reason
// is said. What keeps one is what retention has always passed over or refused: a capture names it (also a capsule, a workspace's or
// a derivation's record, which are captures), it is the generation that a tree and a branch of it have in common (DF238), a pool
// keeps it here, or something reads it now (a view, a mount, an export).
//
// Plan. `lifecycle generations plan` reads the rules (or a file of rules not yet set), every root they select and every
// hold, and writes what would end at an instant, what stays and why, when the next falls due, and what ending it releases: the
// records that only those generations reach, measured by the scan of storage accounting (section 16zo) with the generations
// that end as one owner. Unique bytes are exact; local and remote bytes are what the store allocates to those records now,
// which gc and repack release (their share of a pack's coding stays while others use it). Nothing is predicted: what the
// plan has not measured it does not say.
//
// Run. A pass removes, root by root and oldest first, what the rules end at its instant, deciding again for each generation as
// it removes it: a hold that came since (a view opened, a capture taken) keeps it, so does a rule that was changed. With a
// plan, a pass removes only what the plan named and the rules in force still end, and only generations of the commitment the
// plan saw: a plan is a bound, never an authority. A pass can be bounded (-max) and cut anywhere: what it removed is
// removed, the next pass finds the rest. `serve` carries the rules out at midnights UTC, after the buckets' rules, and when
// they are set.
// =============================================================================

const (
	genRulesFile         = "GENERATION_RULES.json"
	genRulesFormat       = "zeros3-generation-rules"
	genRulesVersion      = 1
	genPlanFormat        = "zeros3-generation-plan"
	genPlanVersion       = 1
	genRulesMax          = 1000
	genRulesMaxBody      = 1 << 20
	zeros3GenRulesPath   = "/_zeros3/v1/lifecycle/generations"
	hookGenerationRemove = "generation-lifecycle-remove" // the generation is decided; nothing is removed yet
)

var (
	errNoGenRules = errors.New("the store has no lifecycle rules for generations")
	errGenRules   = errors.New("lifecycle rules of generations")
	genKinds      = map[string]*rootKind{"volume": volumeKind, "tree": fileTreeKind, "records": recordKind}
)

func genErr(format string, a ...any) error {
	return fmt.Errorf("%w: "+format, append([]any{errGenRules}, a...)...)
}

// GenRules is the file of rules.
type GenRules struct {
	Format  string    `json:"format"`
	Version int       `json:"version"`
	Rules   []GenRule `json:"rules"`
}

// GenRule is one rule.
type GenRule struct {
	ID     string `json:"id"`
	Status string `json:"status,omitempty"` // Enabled (also ""), Disabled
	Kind   string `json:"kind,omitempty"`   // volume, tree, records; "": all three
	Owner  string `json:"owner,omitempty"`  // an owner's name
	Root   string `json:"root,omitempty"`   // one ID
	Days   int    `json:"noncurrent_days"`
	Newer  int    `json:"newer_noncurrent,omitempty"`
}

// genRules is a validated set, and the SHA-256 of its canonical JSON, which a plan records.
type genRules struct {
	file   GenRules
	digest string
}

func (r *GenRule) rank() int {
	n := 0
	if r.Root != "" {
		n += 4
	}
	if r.Owner != "" {
		n += 2
	}
	if r.Kind != "" {
		n++
	}
	return n
}

func (r *GenRule) selects(kind, id, owner string) bool {
	return (r.Kind == "" || r.Kind == kind) && (r.Owner == "" || r.Owner == owner) && (r.Root == "" || r.Root == id)
}

func parseGenRules(b []byte) (*genRules, error) {
	var f GenRules
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if err := d.Decode(&f); err != nil {
		return nil, genErr("%v", err)
	}
	if _, err := d.Token(); err != io.EOF {
		return nil, genErr("data after the rules")
	}
	if f.Format == "" && f.Version == 0 { // a file written by hand
		f.Format, f.Version = genRulesFormat, genRulesVersion
	}
	if f.Format != genRulesFormat || f.Version != genRulesVersion {
		return nil, genErr("format %q version %d is not one of this build", f.Format, f.Version)
	}
	if len(f.Rules) == 0 || len(f.Rules) > genRulesMax {
		return nil, genErr("1 to %d rules", genRulesMax)
	}
	ids, sel := map[string]bool{}, map[[3]string]bool{}
	for i := range f.Rules {
		r := &f.Rules[i]
		if r.ID == "" {
			r.ID = fmt.Sprint(i + 1)
		}
		switch {
		case len(r.ID) > 255 || ids[r.ID] || strings.ContainsFunc(r.ID, func(c rune) bool { return c < ' ' || c == 0x7f || c == utf8.RuneError }):
			return nil, genErr("rule %d: IDs are unique, printable and at most 255 bytes long", i+1)
		case r.Status != "" && r.Status != "Enabled" && r.Status != "Disabled":
			return nil, genErr("rule %q: status is Enabled or Disabled", r.ID)
		case r.Kind != "" && genKinds[r.Kind] == nil:
			return nil, genErr("rule %q: kind is volume, tree or records", r.ID)
		case r.Root != "" && !validSnapshotUUID(r.Root):
			return nil, genErr("rule %q: %q is not the ID of a root", r.ID, r.Root)
		case r.Root != "" && r.Owner != "":
			return nil, genErr("rule %q: a rule for one root names no owner", r.ID)
		case r.Owner != "" && (len(r.Owner) > 255 || !utf8.ValidString(r.Owner)):
			return nil, genErr("rule %q: an owner's name is at most 255 bytes of UTF-8", r.ID)
		case r.Days < 1 || r.Days > lifecycleMaxDays:
			return nil, genErr("rule %q: noncurrent_days is from 1 to %d", r.ID, lifecycleMaxDays)
		case r.Newer < 0 || r.Newer > 1000:
			return nil, genErr("rule %q: newer_noncurrent is from 0 to 1000", r.ID)
		}
		ids[r.ID] = true
		if k := [3]string{r.Kind, r.Owner, r.Root}; sel[k] {
			return nil, genErr("rule %q selects what an earlier rule selects", r.ID)
		} else {
			sel[k] = true
		}
	}
	c, err := json.Marshal(f)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(c)
	return &genRules{file: f, digest: hex.EncodeToString(sum[:])}, nil
}

// ruleOf is the enabled rule of a root, nil if none selects it.
func (g *genRules) ruleOf(kind, id, owner string) *GenRule {
	var best *GenRule
	for i := range g.file.Rules {
		r := &g.file.Rules[i]
		if r.Status != "Disabled" && r.selects(kind, id, owner) && (best == nil || r.rank() > best.rank()) {
			best = r
		}
	}
	return best
}

// loadGenRules reads the store's rules; nil without a file.
func loadGenRules(root string) (*genRules, error) {
	b, err := os.ReadFile(filepath.Join(root, genRulesFile))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	g, err := parseGenRules(b)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", genRulesFile, err)
	}
	return g, nil
}

// SetGenRules replaces the store's rules, or removes them (nil): stage, fsync, rename, fsync, as the tier policy.
func (s *Store) SetGenRules(g *genRules) error {
	if s.sharedOpen {
		return genErr("the store is open read-only")
	}
	s.genMu.Lock()
	err := saveGenRules(s.root, g)
	s.genMu.Unlock()
	if err == nil {
		s.lifecycleRun.Load().poke(false)
	}
	return err
}

// saveGenRules writes the rules of the store at root, or removes them (nil).
func saveGenRules(root string, g *genRules) error {
	path := filepath.Join(root, genRulesFile)
	if g == nil {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return syncDir(root)
	}
	b, err := json.MarshalIndent(g.file, "", "  ")
	if err != nil {
		return err
	}
	tmp := filepath.Join(root, "tmp")
	if err := os.MkdirAll(tmp, 0o755); err != nil {
		return err
	}
	if err := writeFileDurable(tmp, path, append(b, '\n')); err != nil {
		return err
	}
	return syncDir(root)
}

// ---- holds: what keeps a generation, said ----------------------------------------------

// genHolds says why generations of id stay whatever rules say: the captures that name them, the capsules whose members they
// are, the generation a tree has in common with a branch of it, the pools that keep them here, and the views and other readers
// that read them now. Retention (retainRoots, removeRootsIf) decides by the same facts as it removes; this only names them.
func (s *Store) genHolds(k *rootKind, id string, gens []uint64) (map[uint64][]string, error) {
	out := map[uint64][]string{}
	add := func(g uint64, why string) {
		if !slices.Contains(out[g], why) {
			out[g] = append(out[g], why)
		}
	}
	if _, _, err := s.capturedRoots(); err != nil {
		return nil, err
	}
	want := map[string]uint64{}
	for _, g := range gens {
		want[volKey(id, g)] = g
	}
	of := func(holder string) string {
		sid, sg, ok := strings.Cut(holder, "/")
		var n uint64
		if _, err := fmt.Sscanf(sg, "%x", &n); ok && err == nil {
			return volKeyOf(sid, n)
		}
		return holder
	}
	s.vols.mu.Lock()
	for _, holder := range slices.Sorted(maps.Keys(s.vols.captured)) {
		for _, m := range s.vols.captured[holder] {
			if g, ok := want[m]; ok {
				add(g, "capture "+of(holder))
			}
		}
	}
	for _, holder := range slices.Sorted(maps.Keys(s.vols.expHeld)) {
		for _, m := range s.vols.expHeld[holder] {
			if g, ok := want[m]; ok {
				add(g, "capsule "+of(holder))
			}
		}
	}
	for _, g := range gens {
		if s.vols.readers[volKey(id, g)] > 0 {
			add(g, "read now")
		}
	}
	s.vols.mu.Unlock()
	s.views.mu.Lock()
	for _, vid := range slices.Sorted(maps.Keys(s.views.m)) {
		x := s.views.m[vid]
		for _, m := range x.lease.Record.Members {
			if m.Kind != "snapshot" && m.ID == id {
				if _, ok := want[volKey(id, m.Generation)]; ok {
					add(m.Generation, "view "+vid+" until "+x.lease.Record.Expires.UTC().Format(time.RFC3339))
				}
			}
		}
	}
	s.views.mu.Unlock()
	if k == fileTreeKind {
		bases, err := s.ftHolds(id)
		if err != nil {
			return nil, err
		}
		for g, why := range bases {
			add(g, "branch base: "+why)
		}
	}
	for _, g := range gens {
		who, err := s.poolKept(volKey(id, g))
		if err != nil {
			return nil, err
		}
		for _, w := range who {
			add(g, "pool "+w)
		}
	}
	for _, l := range out {
		slices.Sort(l)
	}
	return out, nil
}

// ---- plans -------------------------------------------------------------------------------

// GenPlan is what rules end at an instant, what stays and why, and what ending it releases.
type GenPlan struct {
	Format   string        `json:"format"`
	Version  int           `json:"version"`
	Store    string        `json:"store_id"`
	At       time.Time     `json:"at"`
	Rules    string        `json:"rules_sha256"`
	Roots    []GenPlanRoot `json:"roots"`
	Ends     int           `json:"ends"`           // generations
	Held     int           `json:"held"`           // due, and kept by something
	Next     *time.Time    `json:"next,omitempty"` // nothing that stays falls due before
	Released *UsageBytes   `json:"released,omitempty"`
	Exact    bool          `json:"released_complete,omitempty"` // the scan met no damage
	Measured string        `json:"released_measure,omitempty"`
	Issues   []string      `json:"issues,omitempty"`
}

// GenPlanRoot is one root that a rule selects.
type GenPlanRoot struct {
	Kind        string       `json:"kind"`
	ID          string       `json:"id"`
	Owner       string       `json:"owner,omitempty"`
	Rule        string       `json:"rule"`
	Generations int          `json:"generations"`
	Head        uint64       `json:"head"`
	End         []GenPlanGen `json:"end,omitempty"`
	Held        []GenPlanGen `json:"held,omitempty"`
	Newer       int          `json:"kept_as_newer,omitempty"` // older generations that newer_noncurrent keeps
	Young       int          `json:"not_due,omitempty"`
	Next        *time.Time   `json:"next,omitempty"`
}

// GenPlanGen is a generation of a plan.
type GenPlanGen struct {
	Gen        uint64    `json:"generation"`
	Commitment string    `json:"commitment"`
	Created    time.Time `json:"created"`
	Replaced   time.Time `json:"replaced"` // when the next one was published
	Due        time.Time `json:"due"`
	Bytes      int64     `json:"bytes"` // its apparent size
	Why        []string  `json:"why,omitempty"`
}

// genRoot reads what a decision needs of a generation.
func (s *Store) genRoot(k *rootKind, id string, g uint64) (created time.Time, commit [32]byte, size int64, err error) {
	switch k {
	case volumeKind:
		r, err := s.VolumeRootAt(id, g)
		if err != nil {
			return created, commit, 0, err
		}
		return r.Created, r.commit, r.Size, nil
	case fileTreeKind:
		r, err := s.FileTreeRootAt(id, g)
		if err != nil {
			return created, commit, 0, err
		}
		return r.Created, r.commit, r.Counts.Bytes, nil
	}
	r, err := s.RecordsRootAt(id, g)
	if err != nil {
		return created, commit, 0, err
	}
	return r.Created, r.commit, r.KeyBytes + r.ValueBytes, nil
}

// genSelected lists the roots that rules select, by kind and ID, with their owners.
func (s *Store) genSelected(g *genRules) (out []GenPlanRoot, err error) {
	for _, kind := range []string{"records", "tree", "volume"} {
		k := genKinds[kind]
		ids, err := s.rootIDs(k)
		if err != nil {
			return nil, err
		}
		for _, id := range ids {
			if isOwnerID(id) {
				continue
			}
			owner := ""
			if o := s.ownerOf(kind, id); o != nil {
				owner = o.rec.Name
			}
			r := g.ruleOf(kind, id, owner)
			if r == nil {
				continue
			}
			if k == fileTreeKind {
				if _, err := s.CaptureAt(id, 0, false); err == nil {
					continue // a capture series: `capture prune`
				}
			}
			out = append(out, GenPlanRoot{Kind: kind, ID: id, Owner: owner, Rule: r.ID})
		}
	}
	return out, nil
}

// genDecide fills a selected root's decisions at now; ends are the generations that the rule ends and nothing holds.
func (s *Store) genDecide(g *genRules, pr *GenPlanRoot, now time.Time) error {
	k := genKinds[pr.Kind]
	r := g.ruleOf(pr.Kind, pr.ID, pr.Owner)
	gens, err := s.rootGenerations(k, pr.ID)
	if err != nil {
		return err
	}
	pr.Generations, pr.End, pr.Held, pr.Newer, pr.Young, pr.Next = len(gens), nil, nil, 0, 0, nil
	if len(gens) == 0 || r == nil {
		return nil
	}
	pr.Head = gens[len(gens)-1]
	holds, err := s.genHolds(k, pr.ID, gens[:len(gens)-1])
	if err != nil {
		return err
	}
	next, _, _, err := s.genRoot(k, pr.ID, pr.Head)
	if err != nil {
		return err
	}
	for i := len(gens) - 2; i >= 0; i-- { // newest first: the next one's time is at hand
		created, commit, size, err := s.genRoot(k, pr.ID, gens[i])
		if errors.Is(err, k.none) {
			continue // removed meanwhile
		} else if err != nil {
			return err
		}
		x := GenPlanGen{Gen: gens[i], Commitment: hex.EncodeToString(commit[:]), Created: created, Replaced: next, Bytes: size,
			Due: lifecycleMidnight(next, r.Days)}
		next = created
		switch nth := len(gens) - 1 - i; {
		case nth <= r.Newer:
			pr.Newer++
		case x.Due.After(now):
			pr.Young++
			if pr.Next == nil || x.Due.Before(*pr.Next) {
				pr.Next = &x.Due
			}
		case len(holds[x.Gen]) > 0:
			x.Why = holds[x.Gen]
			pr.Held = append(pr.Held, x)
		default:
			pr.End = append(pr.End, x)
		}
	}
	slices.Reverse(pr.End) // oldest first, as they are removed
	slices.Reverse(pr.Held)
	return nil
}

// PlanGenLifecycle is what rules (the store's, or g) end at now, and, with measure, what that releases.
func (s *Store) PlanGenLifecycle(g *genRules, now time.Time, measure bool) (*GenPlan, error) {
	if g == nil {
		var err error
		if g, err = loadGenRules(s.root); err != nil {
			return nil, err
		} else if g == nil {
			return nil, errNoGenRules
		}
	}
	p := &GenPlan{Format: genPlanFormat, Version: genPlanVersion, Store: s.formatSnapshot().StoreID, At: now.UTC(), Rules: g.digest, Roots: []GenPlanRoot{}}
	roots, err := s.genSelected(g)
	if err != nil {
		return nil, err
	}
	ends := map[string]bool{}
	for i := range roots {
		pr := &roots[i]
		if err := s.genDecide(g, pr, now); errors.Is(err, genKinds[pr.Kind].none) {
			continue
		} else if err != nil {
			return nil, fmt.Errorf("%s %s: %w", pr.Kind, pr.ID, err)
		}
		p.Ends += len(pr.End)
		p.Held += len(pr.Held)
		for _, x := range pr.End {
			ends[pr.Kind+":"+pr.ID+"/"+fmt.Sprint(x.Gen)] = true
		}
		if pr.Next != nil && (p.Next == nil || pr.Next.Before(*p.Next)) {
			p.Next = pr.Next
		}
		p.Roots = append(p.Roots, *pr)
	}
	if measure && len(ends) > 0 {
		rep, err := s.Usage(UsageOptions{Separate: true, Owner: func(r UsageRoot) string {
			if r.Gen > 0 && ends[r.Kind+":"+r.ID+"/"+fmt.Sprint(r.Gen)] {
				return "ends"
			}
			return "stays"
		}})
		if err != nil {
			return nil, err
		}
		for _, o := range rep.Owners {
			if o.Owner == "ends" {
				b := o.Total.Exclusive
				p.Released = &b
				if o.Total.Versions != int64(len(ends)) {
					p.Issues = append(p.Issues, fmt.Sprintf("the scan met %d of the %d generations that end", o.Total.Versions, len(ends)))
				}
			}
		}
		if p.Released == nil {
			p.Released = &UsageBytes{}
		}
		p.Exact = rep.Complete
		p.Measured = "records that only the ending generations reach (storage accounting): unique bytes exactly, local and remote as allocated now"
		for _, iss := range rep.Issues {
			p.Issues = append(p.Issues, iss.Kind+" "+iss.Subject+": "+iss.Detail)
		}
	}
	return p, nil
}

// ---- passes ------------------------------------------------------------------------------

// GenRun is what a pass did.
type GenRun struct {
	At      time.Time       `json:"at"`
	Rules   string          `json:"rules_sha256"`
	Plan    bool            `json:"by_plan,omitempty"`
	Removed []GenRunRemoved `json:"removed"`
	Kept    []GenRunKept    `json:"kept,omitempty"` // named by a plan, or due, and not removed
	Left    int             `json:"left,omitempty"` // due, beyond -max
	Next    *time.Time      `json:"next,omitempty"`
	Millis  int64           `json:"ms"`
}

type GenRunRemoved struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
	Gen  uint64 `json:"generation"`
}

type GenRunKept struct {
	GenRunRemoved
	Why string `json:"why"`
}

// RunGenLifecycle removes what the store's rules end at now, at most max generations (0: all). With a plan, only what it names
// and the rules still end, at the commitments it saw.
func (s *Store) RunGenLifecycle(ctx context.Context, plan *GenPlan, now time.Time, max int) (*GenRun, error) {
	start := time.Now()
	g, err := loadGenRules(s.root)
	if err != nil {
		return nil, err
	} else if g == nil {
		return nil, errNoGenRules
	}
	if s.sharedOpen {
		return nil, genErr("the store is open read-only")
	}
	if plan != nil && plan.Store != s.formatSnapshot().StoreID {
		return nil, genErr("the plan is of store %s", plan.Store)
	}
	s.genMu.Lock()
	defer s.genMu.Unlock()
	run := &GenRun{At: now.UTC(), Rules: g.digest, Plan: plan != nil, Removed: []GenRunRemoved{}}
	type want struct {
		commit string
		named  bool
	}
	var named map[string]want
	if plan != nil {
		named = map[string]want{}
		for _, pr := range plan.Roots {
			for _, x := range pr.End {
				named[pr.Kind+":"+volKeyOf(pr.ID, x.Gen)] = want{x.Commitment, true}
			}
		}
	}
	roots, err := s.genSelected(g)
	if err != nil {
		return nil, err
	}
	kept := func(pr *GenPlanRoot, gen uint64, why string) {
		run.Kept = append(run.Kept, GenRunKept{GenRunRemoved{pr.Kind, pr.ID, gen}, why})
	}
	for i := range roots {
		pr := &roots[i]
		if ctx.Err() != nil {
			return run, ctx.Err()
		}
		k := genKinds[pr.Kind]
		if err := s.genDecide(g, pr, now); errors.Is(err, k.none) {
			continue
		} else if err != nil {
			return run, fmt.Errorf("%s %s: %w", pr.Kind, pr.ID, err)
		}
		if pr.Next != nil && (run.Next == nil || pr.Next.Before(*run.Next)) {
			run.Next = pr.Next
		}
		for _, x := range pr.Held {
			key := pr.Kind + ":" + volKeyOf(pr.ID, x.Gen)
			if plan == nil || named[key].named {
				kept(pr, x.Gen, strings.Join(x.Why, "; "))
				delete(named, key)
			}
		}
		for _, x := range pr.End {
			key := pr.Kind + ":" + volKeyOf(pr.ID, x.Gen)
			if plan != nil {
				w := named[key]
				if !w.named {
					continue // not in the plan
				}
				delete(named, key)
				if w.commit != x.Commitment {
					kept(pr, x.Gen, "not the generation the plan saw")
					continue
				}
			}
			if max > 0 && len(run.Removed) >= max {
				run.Left++
				continue
			}
			fireTestHook(hookGenerationRemove)
			n, err := s.retainRoots(k, pr.ID, []uint64{x.Gen}) // decides again by what holds it now
			if err != nil {
				return run, fmt.Errorf("%s %s: %w", pr.Kind, volKeyOf(pr.ID, x.Gen), err)
			}
			if n == 0 {
				why := "kept by what holds it now"
				if h, err := s.genHolds(k, pr.ID, []uint64{x.Gen}); err == nil && len(h[x.Gen]) > 0 {
					why = strings.Join(h[x.Gen], "; ")
				} else if _, _, _, err := s.genRoot(k, pr.ID, x.Gen); errors.Is(err, k.none) {
					why = "removed meanwhile"
				}
				kept(pr, x.Gen, why)
				continue
			}
			run.Removed = append(run.Removed, GenRunRemoved{pr.Kind, pr.ID, x.Gen})
		}
	}
	for _, key := range slices.Sorted(maps.Keys(named)) { // what a plan named and the rules in force do not end now
		kind, rest, _ := strings.Cut(key, ":")
		id, gs, _ := strings.Cut(rest, "@")
		var gen uint64
		fmt.Sscan(gs, &gen)
		why := "the rules in force do not end it now"
		if _, _, _, err := s.genRoot(genKinds[kind], id, gen); errors.Is(err, genKinds[kind].none) {
			why = "removed meanwhile"
		}
		run.Kept = append(run.Kept, GenRunKept{GenRunRemoved{kind, id, gen}, why})
	}
	run.Millis = time.Since(start).Milliseconds()
	if len(run.Removed) > 0 {
		s.maintTouch()
	}
	return run, nil
}

// genSweep is the server's pass at midnights (section 16zs2's runner calls it): when rules are new, when a root fell due, or at a
// midnight after the store published something. It returns when to look again.
func (s *Store) genSweep(ctx context.Context, now time.Time) time.Time {
	k := &s.genSeen
	k.mu.Lock()
	defer k.mu.Unlock()
	g, err := loadGenRules(s.root)
	if err != nil || g == nil {
		if err != nil && k.err != err.Error() {
			log.Printf("zeros3: %v", err)
		}
		if k.err = ""; err != nil {
			k.err = err.Error()
		}
		return time.Time{}
	}
	s.vols.mu.Lock()
	published := s.vols.published
	s.vols.mu.Unlock()
	if k.rules == g.digest && (k.next.IsZero() || k.next.After(now)) && (published == k.published || k.look.After(now)) {
		return cmp.Or(k.next, k.look)
	}
	k.mu.Unlock()
	run, err := s.RunGenLifecycle(ctx, nil, now, 0)
	k.mu.Lock()
	if err != nil {
		if ctx.Err() == nil {
			log.Printf("zeros3: lifecycle rules of generations: %v", err)
		}
		k.err = err.Error()
		return now.Add(lifecycleRetry)
	}
	k.rules, k.published, k.look, k.last, k.err = g.digest, published, lifecycleMidnight(now, 0), run, ""
	k.next = time.Time{}
	if run.Next != nil {
		k.next = *run.Next
	}
	if len(run.Removed) > 0 {
		line, _ := json.Marshal(run)
		log.Printf("zeros3: lifecycle of generations: %s", line)
	}
	if len(run.Kept) > 0 && k.next.IsZero() || len(run.Kept) > 0 && k.next.After(now.Add(lifecycleRetry)) {
		k.next = now.Add(lifecycleRetry) // what is held is tried again
	}
	return cmp.Or(k.next, k.look)
}

// genSeen is the server's last pass.
type genSeen struct {
	mu        sync.Mutex
	rules     string
	published uint64
	look      time.Time
	next      time.Time
	last      *GenRun
	err       string
}

// GenStatus is GET of the rules' path.
type GenStatus struct {
	Rules *GenRules `json:"rules,omitempty"`
	Last  *GenRun   `json:"last,omitempty"`
	Next  string    `json:"next,omitempty"`
	Error string    `json:"error,omitempty"`
}

// ---- server ------------------------------------------------------------------------------

type genRequest struct {
	Rules json.RawMessage `json:"rules,omitempty"` // of a plan: rules not yet set
	At    *time.Time      `json:"at,omitempty"`
	Plan  *GenPlan        `json:"plan,omitempty"` // of a run
	Max   int             `json:"max,omitempty"`
	Bytes *bool           `json:"measure,omitempty"` // of a plan: what ending releases (default true)
}

func (srv *Server) handleGenLifecycle(w http.ResponseWriter, r *http.Request, rawQuery string, check payloadCheck) {
	s := srv.store
	body, ok := readBufferedBodyLimit(w, r, zeros3GenRulesPath, check, genRulesMaxBody)
	if !ok {
		return
	}
	fail := func(err error) {
		switch {
		case errors.Is(err, errNoGenRules):
			writeSyncError(w, http.StatusNotFound, "NoSuchLifecycleConfiguration", err.Error())
		case errors.Is(err, errGenRules):
			writeSyncError(w, http.StatusBadRequest, "InvalidArgument", err.Error())
		default:
			writeSyncError(w, http.StatusInternalServerError, "InternalError", err.Error())
		}
	}
	req := genRequest{}
	if r.Method == http.MethodPost && len(body) > 0 {
		d := json.NewDecoder(bytes.NewReader(body))
		d.DisallowUnknownFields()
		if err := d.Decode(&req); err != nil {
			fail(genErr("%v", err))
			return
		}
	}
	now := time.Now()
	if req.At != nil {
		now = *req.At
	}
	switch {
	case r.Method == http.MethodGet && rawQuery == "":
		g, err := loadGenRules(s.root)
		st := GenStatus{}
		if err != nil {
			st.Error = err.Error()
		} else if g != nil {
			st.Rules = &g.file
		}
		k := &s.genSeen
		k.mu.Lock()
		st.Last = k.last
		if !k.next.IsZero() {
			st.Next = k.next.Format(time.RFC3339)
		}
		if st.Error == "" {
			st.Error = k.err
		}
		k.mu.Unlock()
		writeSyncJSON(w, http.StatusOK, st)
	case r.Method == http.MethodPut && rawQuery == "":
		g, err := parseGenRules(body)
		if err == nil {
			err = s.SetGenRules(g)
		}
		if err != nil {
			fail(err)
			return
		}
		writeSyncJSON(w, http.StatusOK, g.file)
	case r.Method == http.MethodDelete && rawQuery == "":
		if err := s.SetGenRules(nil); err != nil {
			fail(err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	case r.Method == http.MethodPost && rawQuery == "plan=":
		var g *genRules
		if len(req.Rules) > 0 {
			var err error
			if g, err = parseGenRules(req.Rules); err != nil {
				fail(err)
				return
			}
		}
		p, err := s.PlanGenLifecycle(g, now, req.Bytes == nil || *req.Bytes)
		if err != nil {
			fail(err)
			return
		}
		writeSyncJSON(w, http.StatusOK, p)
	case r.Method == http.MethodPost && rawQuery == "run=":
		run, err := s.RunGenLifecycle(r.Context(), req.Plan, now, req.Max)
		if err != nil {
			fail(err)
			return
		}
		writeSyncJSON(w, http.StatusOK, run)
	default:
		writeSyncError(w, http.StatusBadRequest, "InvalidRequest", "GET, PUT and DELETE the rules; POST ?plan= or ?run=")
	}
}

// ---- CLI -----------------------------------------------------------------------------------

const genLifecycleUsage = `usage: zeros3 lifecycle generations COMMAND (-store DIR | -endpoint URL) ...

  put FILE                  the rules (GENERATION_RULES.json's form) replace the store's
  get                       the store's rules
  delete                    no rules: nothing ends by them
  plan [-rules FILE] [-at RFC3339] [-out FILE] [-measure=false]
                            what the rules (or those in FILE) end at the instant, what stays and why, and what ending it releases
  run [-plan FILE] [-max N] remove what the rules end now; with a plan only what it names and the rules still end
  status                    the server's last pass (online only)

A rule: {"id","status","kind":"volume|tree|records","owner","root","noncurrent_days","newer_noncurrent"}; the most specific rule of a
root is its rule. The newest generation never ends; a generation that a capture, capsule, branch, pool or view needs stays.`

func runGenLifecycleCLI(args []string) {
	usage := func() { fmt.Fprintln(os.Stderr, genLifecycleUsage); os.Exit(2) }
	if len(args) == 0 {
		usage()
	}
	cmd := args[0]
	f := flag.NewFlagSet("lifecycle generations "+cmd, flag.ExitOnError)
	f.Usage = func() { fmt.Fprintln(f.Output(), genLifecycleUsage) }
	dir := f.String("store", "", "")
	file := f.String("rules", "", "")
	when := f.String("at", "", "")
	out := f.String("out", "", "")
	planFile := f.String("plan", "", "")
	most := f.Int("max", 0, "")
	measure := f.Bool("measure", true, "")
	online := snapshotExportFlags(f)
	f.Parse(args[1:])
	cfg, remote := online()
	if remote == (*dir != "") || (cmd == "put") != (f.NArg() == 1) || f.NArg() > 1 || cmd == "status" && !remote ||
		!slices.Contains([]string{"put", "get", "delete", "plan", "run", "status"}, cmd) {
		usage()
	}
	fail := func(err error) {
		if err != nil {
			fmt.Fprintf(os.Stderr, "zeros3: lifecycle generations: %v\n", err)
			os.Exit(1)
		}
	}
	req := genRequest{Max: *most, Bytes: measure}
	if *when != "" {
		at, err := time.Parse(time.RFC3339, *when)
		fail(err)
		req.At = &at
	}
	var rules []byte
	if name := cmp.Or(*file, f.Arg(0)); name != "" {
		var err error
		rules, err = os.ReadFile(name)
		fail(err)
		_, err = parseGenRules(rules)
		fail(err)
		req.Rules = rules
	}
	if *planFile != "" {
		b, err := os.ReadFile(*planFile)
		fail(err)
		var p GenPlan
		fail(json.Unmarshal(b, &p))
		if p.Format != genPlanFormat || p.Version != genPlanVersion {
			fail(genErr("%s is no plan of this build", *planFile))
		}
		req.Plan = &p
	}
	print := func(v any) {
		if p, ok := v.(*GenPlan); ok && *out != "" {
			b, err := json.MarshalIndent(p, "", "  ")
			fail(err)
			fail(os.WriteFile(*out, append(b, '\n'), 0o644))
		}
		volPrint(v)
	}
	if remote {
		call := func(method, query string, body []byte) []byte {
			path := zeros3GenRulesPath
			if query != "" {
				path += "?" + query
			}
			resp, data, err := cfg.signAndDoLimit(context.Background(), method, path, body, nil, 64<<20)
			fail(err)
			if resp.StatusCode >= 300 {
				fail(nativeError(resp, data))
			}
			return data
		}
		switch cmd {
		case "put":
			call(http.MethodPut, "", rules)
		case "delete":
			call(http.MethodDelete, "", nil)
		case "get", "status":
			var st GenStatus
			fail(json.Unmarshal(call(http.MethodGet, "", nil), &st))
			if cmd == "get" {
				if st.Rules == nil {
					fail(errNoGenRules)
				}
				volPrint(st.Rules)
			} else {
				volPrint(st)
			}
		case "plan", "run":
			b, err := json.Marshal(req)
			fail(err)
			if cmd == "plan" {
				var p GenPlan
				fail(json.Unmarshal(call(http.MethodPost, "plan=", b), &p))
				print(&p)
			} else {
				var run GenRun
				fail(json.Unmarshal(call(http.MethodPost, "run=", b), &run))
				print(&run)
			}
		}
		return
	}
	var s *Store
	var err error
	if cmd == "plan" || cmd == "get" {
		s, err = OpenStoreShared(*dir)
		fail(err)
		defer s.Close()
	} else {
		lock, lerr := acquireStoreLock(*dir, true)
		fail(lerr)
		defer lock.release()
		s, err = OpenStore(*dir)
		fail(err)
		defer s.Close()
	}
	now := time.Now()
	if req.At != nil {
		now = *req.At
	}
	switch cmd {
	case "put":
		g, _ := parseGenRules(rules)
		fail(s.SetGenRules(g))
	case "delete":
		fail(s.SetGenRules(nil))
	case "get":
		g, err := loadGenRules(s.root)
		fail(err)
		if g == nil {
			fail(errNoGenRules)
		}
		volPrint(g.file)
	case "plan":
		var g *genRules
		if rules != nil {
			g, _ = parseGenRules(rules)
		}
		p, err := s.PlanGenLifecycle(g, now, *measure)
		fail(err)
		print(p)
	case "run":
		run, err := s.RunGenLifecycle(context.Background(), req.Plan, time.Now(), *most)
		if run != nil {
			print(run)
		}
		fail(err)
	}
}
