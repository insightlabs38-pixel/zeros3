from pathlib import Path
import sys
p=Path(sys.argv[1]).read_text()
a=p.index('func (m *changesMirror) resync(')
b=p.index('// s3Get reads',a)
s=p[a:b]
def sub(x,y):
 global s
 assert s.count(x)==1,(x,s.count(x))
 s=s.replace(x,y)
sub('''\t_, end, err := m.src(ctx, ChangesQuery{Bucket: m.st.Bucket, Prefix: m.st.Prefix, Snapshot: true},''','''    versioned := false
    h, end, err := m.src(ctx, ChangesQuery{Bucket: m.st.Bucket, Prefix: m.st.Prefix, Snapshot: true},''')
sub('m.st.Versioned = e.Versioning == versioningEnabled','versioned = e.Versioning == versioningEnabled')
sub('''\tm.st.Pending = nil
\tif err := m.settle(ctx, want);''','''    if h.Store == "" || m.st.Store != "" && m.st.Store != h.Store {
        return fmt.Errorf("changes mirror: the snapshot is of store %s, the backup of %s", h.Store, m.st.Store)
    }
    m.st.Store, m.st.Versioned = h.Store, versioned
    m.st.Pending = nil
    if err := m.settle(ctx, want);''')
sub('''\t\twant := map[string]*ChangeObject{}
\t\tq := ChangesQuery''','''        want := map[string]*ChangeObject{}
        versioned := m.st.Versioned
        q := ChangesQuery''')
sub('''\t\t\tcase "bucket-delete":
\t\t\t\tfor k := range m.st.Objects {''','''            case "bucket-delete":
                versioned = false
                for _, k := range m.st.Pending {
                    want[k] = nil
                }
                for k := range m.st.Objects {''')
sub('''\t\t\tcase "bucket-config":
\t\t\t\tif e.Versioning == versioningEnabled {
\t\t\t\t\tm.st.Versioned = true
\t\t\t\t}''','''            case "bucket-config":
                if e.Versioning == versioningEnabled {
                    versioned = true
                }''')
sub('''\t\tif m.st.Store == "" {''','''        if h.Store == "" {
            return errors.New("changes mirror: the feed has no store identity")
        }
        if m.st.Store == "" {''')
sub('''\t\tif err := m.settle(ctx, want);''','''        m.st.Versioned = versioned
        if err := m.settle(ctx, want);''')
p=p[:a]+s+p[b:]
Path(sys.argv[2]).write_text(p)
