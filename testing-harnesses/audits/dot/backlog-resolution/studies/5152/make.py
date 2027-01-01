from pathlib import Path
import subprocess,tempfile
R=Path(__file__).resolve().parents[2]
p=R/'replay5086/zeros3.go';s=p.read_text()
a='''if p.typed == nil || p.typed.read[0] == nil || base.SchemaHash != ours.SchemaHash || ours.SchemaHash != theirs.SchemaHash {
			return nil, fmt.Errorf("%w: independent_fields needs three identical typed schemas", errRecords)
		}'''
b='''if p.typed == nil || !p.typed.independentSchemas() {
			return nil, fmt.Errorf("%w: independent_fields needs identical schemas or a name-only evolution on ours", errRecords)
		}'''
assert s.count(a)==1;s=s.replace(a,b)
marker='// independentEdit combines non-overlapping changes only when every changed field is explicitly independent.'
helper='''// independentSchemas permits the existing identical-schema lane, and only a name-only evolution
// already installed on ours. Prove the canonical schema bytes with old names and number restored;
// no field addition/removal, default/state/type change or new key representation may enter this lane.
func (m *typedMerge) independentSchemas() bool {
    if m.read[0] == nil { return false }
    base, ours, theirs := m.read[0].schema, m.read[1].schema, m.read[2].schema
    if base.hash == ours.hash && ours.hash == theirs.hash { return true }
    if base.hash != theirs.hash || m.schema.hash != ours.hash || base.Number >= ours.Number || len(base.Fields) != len(ours.Fields) { return false }
    historical, err := m.read[1].schemaAt(base.Number)
    if err != nil || historical.hash != base.hash { return false }
    // Every intermediate schema must prove name-only, not merely a final reversion of a default.
    for number := base.Number+1; number <= ours.Number; number++ {
        current, err := m.read[1].schemaAt(number)
        if err != nil || len(current.Fields) != len(base.Fields) { return false }
        x, err := parseTypedSchema(current.raw)
        if err != nil { return false }
        x.Number = base.Number
        for i := range x.Fields {
            if x.Fields[i].ID != base.Fields[i].ID { return false }
            x.Fields[i].Name = base.Fields[i].Name
        }
        if x.seal() != nil || !bytes.Equal(x.raw, base.raw) { return false }
    }
    return true
}

'''
assert s.count(marker)==1;s=s.replace(marker,helper+marker)
a='''// The caller validated the three identical schemas and gives a real conflict. Insertion/deletion and same-field'''
b='''// The caller validated the schemas' identical representation (names may differ) and gives a real conflict. Insertion/deletion and same-field'''
assert s.count(a)==1;s=s.replace(a,b)
a='''sels[i] = &typedSel{t: m.read[i], want: m.schema.vals, plans: map[uint32]*typedPlan{}, sizes: true}'''
b='''// Project each historical row using the already-selected result schema, as typedMerge.same does.
		r := m.read[i]
		sels[i] = &typedSel{t: &TypedReader{rd:r.rd, schema:m.schema, schemas:r.schemas}, want: m.schema.vals, plans: map[uint32]*typedPlan{}, sizes: true}'''
assert s.count(a)==1;s=s.replace(a,b)
with tempfile.TemporaryDirectory(dir='/tmp') as d:
 q=Path(d)/'zeros3.go';q.write_text(s)
 subprocess.run(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt','-w',str(q)],check=True)
 out=subprocess.run(['diff','-u','--label','a/zeros3.go','--label','b/zeros3.go',str(p),str(q)],capture_output=True,check=False);assert out.returncode==1
 (R/'studies/5152/native.patch').write_bytes(out.stdout)
 (R/'studies/5152/out/preflight-engine.txt').write_text(subprocess.check_output(['git','hash-object',str(q)],text=True))
