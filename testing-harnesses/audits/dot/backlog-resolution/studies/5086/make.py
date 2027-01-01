from pathlib import Path
import sys
p=Path(sys.argv[1]); s=p.read_text()
def sub(old,new):
 global s
 assert s.count(old)==1,old[:120]
 s=s.replace(old,new,1)
sub('Resolve []RecordsResolve `json:"resolve,omitempty"` // each must name a record in conflict','Resolve []RecordsResolve `json:"resolve,omitempty"` // each must name a record in conflict\n\tIndependentFields []uint32 `json:"independent_fields,omitempty"` // explicit non-key fields whose changes may be combined on matching typed schemas')
sub('if len(q.Note) > recMaxNote || q.Limit < 0 || len(q.Resolve) > recBatchOps {','if len(q.IndependentFields) > tqMaxFields || len(q.IndependentFields) > 0 && q.Prefer != "" {\n\t\treturn bad("independent_fields cannot be combined with prefer, and may have at most %d entries", tqMaxFields)\n\t}\n\tif len(q.Note) > recMaxNote || q.Limit < 0 || len(q.Resolve) > recBatchOps {')
sub('\tresolve := map[string]int{}\n\tfor i := range q.Resolve {','''	if len(q.IndependentFields) > 0 {
		if p.typed == nil || p.typed.read[0] == nil || base.SchemaHash != ours.SchemaHash || ours.SchemaHash != theirs.SchemaHash {
			return nil, fmt.Errorf("%w: independent_fields needs three identical typed schemas", errRecords)
		}
		p.typed.independent = make(map[uint32]bool, len(q.IndependentFields))
		for _, id := range q.IndependentFields {
			i, ok := p.typed.schema.byID(id)
			if !ok || slices.Contains(p.typed.schema.key, i) || p.typed.independent[id] {
				return nil, fmt.Errorf("%w: independent field %d is unknown, a key, or repeated", errRecords, id)
			}
			p.typed.independent[id] = true
		}
	}
	resolve := map[string]int{}
	for i := range q.Resolve {''')
sub('\t\tswitch take {\n\t\tcase "ours":\n\t\tcase "theirs":\n\t\t\tp.rows', '''		if !named && p.typed != nil && len(p.typed.independent) > 0 {
			op, ok, err := p.typed.independentEdit(t.key, t.from, o.to, t.to)
			if err != nil {
				return nil, err
			}
			if ok {
				if len(op.Set) != 0 {
					if len(p.typed.auto)+len(p.typed.ops) >= recBatchOps {
						return nil, fmt.Errorf("%w: independently merged rows exceed the typed batch operation budget", errRecords)
					}
					p.typed.auto = append(p.typed.auto, op)
				}
				p.Resolved++
				continue
			}
		}
		switch take {
		case "ours":
		case "theirs":
			p.rows''')
sub('fresh  map[int][]byte           // places in the rows of values that are not in the store','fresh  map[int][]byte           // places in the rows of values that are not in the store\n\tindependent map[uint32]bool // explicitly permitted fields, exact schema only\n\tauto []TypedOp // independently merged updates, staged against ours\n\tautoBytes int64 // selected value materialization before staging')
sub('// show puts a conflict\'s key and rows into words that a client reads; large values by their digests.','''// independentEdit combines non-overlapping changes only when every changed field is explicitly independent.
// The caller validated the three identical schemas and gives a real conflict. Insertion/deletion and same-field
// disagreement remain conflicts. Compare native state and values, materializing only a chosen remote large value.
func (m *typedMerge) independentEdit(key string, base, ours, theirs []byte) (TypedOp, bool, error) {
	if base == nil || ours == nil || theirs == nil {
		return TypedOp{}, false, nil
	}
	var rows [3]TypedRow
	var sels [3]*typedSel
	for i, raw := range [][]byte{base, ours, theirs} {
		sels[i] = &typedSel{t: m.read[i], want: m.schema.vals, plans: map[uint32]*typedPlan{}, sizes: true}
		if err := sels[i].row(key, raw, &rows[i]); err != nil {
			return TypedOp{}, false, err
		}
	}
	var take []int
	for j, i := range m.schema.vals {
		f := &m.schema.Fields[i]
		b, o, t := &rows[0].Values[j], &rows[1].Values[j], &rows[2].Values[j]
		oc, tc := !f.Type.equal(b, o), !f.Type.equal(b, t)
		if (oc || tc) && !m.independent[f.ID] || oc && tc && !f.Type.equal(o, t) {
			return TypedOp{}, false, nil
		}
		if tc && !oc {
			take = append(take, j)
		}
	}
	if len(take) == 0 {
		// Theirs is a semantic subset of ours; the explicit policy permits keeping ours.
		return TypedOp{}, true, nil
	}
	tuple := key[1:]
	ks, err := m.schema.readTuple([]byte(tuple), nil)
	if err != nil {
		return TypedOp{}, false, err
	}
	op := TypedOp{Op: "update", Key: ks}
	for _, j := range take {
		f := &m.schema.Fields[m.schema.vals[j]]
		v := rows[2].Values[j]
		// A referenced large value is fetched only after the whole merge is conflict-free.
		v.B = bytes.Clone(v.B)
		op.Set = append(op.Set, TypedCell{f.ID, v})
	}
	return op, true, nil
}

// show puts a conflict's key and rows into words that a client reads; large values by their digests.''')
sub('if len(m.ops) > 0 {\n\t\tb := &TypedBatch{}','if len(m.ops)+len(m.auto) > 0 {\n\t\tif len(m.ops)+len(m.auto) > recBatchOps {\n\t\t\treturn nil, fmt.Errorf("%w: merged rows exceed the typed batch operation budget", errRecords)\n\t\t}\n\t\tb := &TypedBatch{Ops: slices.Clone(m.auto)}\n\t\tfor i := range b.Ops {\n\t\t\to := &b.Ops[i]\n\t\t\ttuple, err := m.schema.wholeKey(o.Key)\n\t\t\tif err != nil { return nil, err }\n\t\t\tsel := &typedSel{t: m.read[2]}\n\t\t\tfor j := range o.Set {\n\t\t\t\tc := &o.Set[j]\n\t\t\t\tif c.Size > recBatchBytes-m.autoBytes { return nil, fmt.Errorf("%w: independent field materialization exceeds the typed batch byte budget", errRecords) }\n\t\t\t\tm.autoBytes += c.Size\n\t\t\t\tif c.State == TypedUnread { if err := sel.fetch(c.ID, tuple, &c.TypedValue); err != nil { return nil, err } }\n\t\t\t}\n\t\t}')
p.write_text(s)
