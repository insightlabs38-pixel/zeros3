package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"unicode/utf16"
)

type gptRecord1697 struct {
	Index            int
	Start, Length    int64
	Type, GUID, Name string
	Attributes       uint64
}
type gptLayout1697 struct {
	Size, Sector, First, Last int64
	Disk                      string
	Count, EntryBytes         uint32
	Entries                   []gptRecord1697
}

func guid1697(in []byte) string {
	var b [16]byte
	copy(b[:], in)
	b[0], b[3] = b[3], b[0]
	b[1], b[2] = b[2], b[1]
	b[4], b[5] = b[5], b[4]
	b[6], b[7] = b[7], b[6]
	x := hex.EncodeToString(b[:])
	return x[:8] + "-" + x[8:12] + "-" + x[12:16] + "-" + x[16:20] + "-" + x[20:]
}

type counted1697 struct {
	io.ReaderAt
	bytes int64
}

func (r *counted1697) ReadAt(p []byte, o int64) (int, error) {
	n, e := r.ReaderAt.ReadAt(p, o)
	r.bytes += int64(n)
	return n, e
}

type flip1697 struct {
	io.ReaderAt
	at int64
}

func (r flip1697) ReadAt(p []byte, off int64) (int, error) {
	n, e := r.ReaderAt.ReadAt(p, off)
	if r.at >= off && r.at-off < int64(n) {
		p[r.at-off] ^= 1
	}
	return n, e
}
func parseGPT1697(r io.ReaderAt, size, sector, budget int64) (gptLayout1697, error) {
	var out gptLayout1697
	bad := func(msg string) (gptLayout1697, error) { return gptLayout1697{}, fmt.Errorf("GPT: %s", msg) }
	if (sector != 512 && sector != 4096) || size < sector*4 || size%sector != 0 {
		return bad("geometry")
	}
	last := uint64(size/sector - 1)
	read := func(off int64, p []byte) error {
		n, e := r.ReadAt(p, off)
		if n != len(p) {
			return io.ErrUnexpectedEOF
		}
		return e
	}
	mbr := make([]byte, sector)
	if e := read(0, mbr); e != nil {
		return out, e
	}
	if mbr[510] != 0x55 || mbr[511] != 0xaa || mbr[450] != 0xee || binary.LittleEndian.Uint32(mbr[454:]) != 1 || uint64(binary.LittleEndian.Uint32(mbr[458:])) != min(last, uint64(0xffffffff)) || !isZero1697(mbr[462:510]) {
		return bad("protective MBR")
	}
	type header struct {
		self, other, first, last, table uint64
		count, entry, crc               uint32
		disk                            string
	}
	readHeader := func(at uint64) (h header, e error) {
		p := make([]byte, sector)
		if e = read(int64(at)*sector, p); e != nil {
			return
		}
		if string(p[:8]) != "EFI PART" || binary.LittleEndian.Uint32(p[8:]) != 0x10000 {
			return h, fmt.Errorf("GPT header signature/revision")
		}
		n := binary.LittleEndian.Uint32(p[12:])
		if n < 92 || int64(n) > sector || binary.LittleEndian.Uint32(p[20:]) != 0 {
			return h, fmt.Errorf("GPT header size")
		}
		want := binary.LittleEndian.Uint32(p[16:])
		clear(p[16:20])
		if crc32.ChecksumIEEE(p[:n]) != want {
			return h, fmt.Errorf("GPT header CRC")
		}
		h = header{self: binary.LittleEndian.Uint64(p[24:]), other: binary.LittleEndian.Uint64(p[32:]), first: binary.LittleEndian.Uint64(p[40:]), last: binary.LittleEndian.Uint64(p[48:]), disk: guid1697(p[56:72]), table: binary.LittleEndian.Uint64(p[72:]), count: binary.LittleEndian.Uint32(p[80:]), entry: binary.LittleEndian.Uint32(p[84:]), crc: binary.LittleEndian.Uint32(p[88:])}
		return
	}
	a, e := readHeader(1)
	if e != nil {
		return out, e
	}
	b, e := readHeader(last)
	if e != nil {
		return out, e
	}
	if a.self != 1 || a.other != last || b.self != last || b.other != 1 || a.first != b.first || a.last != b.last || a.disk != b.disk || a.count != b.count || a.entry != b.entry || a.crc != b.crc || a.first > a.last || a.last >= last || a.first < 2 || a.disk == "00000000-0000-0000-0000-000000000000" {
		return bad("reciprocal headers")
	}
	if a.count == 0 || a.entry < 128 || a.entry&(a.entry-1) != 0 {
		return bad("entry geometry")
	}
	tableBytes := uint64(a.count) * uint64(a.entry)
	if tableBytes > uint64(size) || budget <= 0 || tableBytes > uint64(budget) {
		return bad("inspection table budget")
	}
	sectors := (tableBytes + uint64(sector) - 1) / uint64(sector)
	if a.table < 2 || a.table > a.first || sectors > a.first-a.table || b.table <= b.last || b.table >= last || sectors > last-b.table {
		return bad("entry array placement")
	}
	prove := func(h header) ([32]byte, error) {
		crc := crc32.NewIEEE()
		hash := sha256.New()
		n, e := io.Copy(io.MultiWriter(crc, hash), io.NewSectionReader(r, int64(h.table)*sector, int64(tableBytes)))
		var s [32]byte
		copy(s[:], hash.Sum(nil))
		if e != nil || n != int64(tableBytes) || crc.Sum32() != h.crc {
			return s, fmt.Errorf("GPT entry array CRC")
		}
		return s, nil
	}
	ah, e := prove(a)
	if e != nil {
		return out, e
	}
	bh, e := prove(b)
	if e != nil {
		return out, e
	}
	if ah != bh {
		return bad("entry copies differ")
	}
	out = gptLayout1697{Size: size, Sector: sector, First: int64(a.first) * sector, Last: int64(a.last+1) * sector, Disk: a.disk, Count: a.count, EntryBytes: a.entry}
	seen := map[string]bool{a.disk: true}
	entry := make([]byte, 128)
	for i := uint32(0); i < a.count; i++ {
		if e = read(int64(a.table)*sector+int64(i)*int64(a.entry), entry); e != nil {
			return out, e
		}
		if isZero1697(entry[:16]) {
			continue
		}
		typ, id := guid1697(entry[:16]), guid1697(entry[16:32])
		start, end := binary.LittleEndian.Uint64(entry[32:]), binary.LittleEndian.Uint64(entry[40:])
		if seen[id] || isZero1697(entry[16:32]) || start < a.first || end > a.last || end < start {
			return bad("entry extent or GUID")
		}
		seen[id] = true
		var u []uint16
		for j := 56; j < 128; j += 2 {
			n := binary.LittleEndian.Uint16(entry[j:])
			if n == 0 {
				break
			}
			u = append(u, n)
		}
		decoded := utf16.Decode(u)
		if !reflect.DeepEqual(utf16.Encode(decoded), u) && len(u) > 0 {
			return bad("invalid partition name")
		}
		out.Entries = append(out.Entries, gptRecord1697{Index: int(i) + 1, Start: int64(start) * sector, Length: int64(end-start+1) * sector, Type: typ, GUID: id, Name: string(decoded), Attributes: binary.LittleEndian.Uint64(entry[48:])})
	}
	sorted := append([]gptRecord1697(nil), out.Entries...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Start < sorted[j].Start })
	for i := 1; i < len(sorted); i++ {
		if sorted[i].Start < sorted[i-1].Start+sorted[i-1].Length {
			return bad("overlapping partitions")
		}
	}
	return out, nil
}
func isZero1697(b []byte) bool {
	for _, x := range b {
		if x != 0 {
			return false
		}
	}
	return true
}
func TestBacklogNativeGPTInspection1702(t *testing.T) {
	tool := os.Getenv("ZEROS3_1697_SFDISK")
	if tool == "" {
		t.Fatal("sfdisk unavailable")
	}
	source, e := os.ReadFile("/tmp/zs-base207/zeros3.go")
	if e != nil {
		t.Fatal(e)
	}
	for _, arm := range []struct{ size, sector int64 }{{24 << 20, 512}, {24 << 20, 4096}, {3 << 40, 512}} {
		dir := t.TempDir()
		raw := filepath.Join(dir, "external.raw")
		f, e := os.Create(raw)
		if e != nil {
			t.Fatal(e)
		}
		if e = f.Truncate(arm.size); e != nil {
			t.Fatal(e)
		}
		f.Close()
		script := fmt.Sprintf("label: gpt\nlabel-id: 12D41E02-380B-4D0C-A196-87FEA7D03408\nunit: sectors\nsector-size: %d\n\nstart=%d,size=%d,type=0FC63DAF-8483-4772-8E79-3D69D8477DE4,uuid=7B819B62-8984-4CEB-A047-93E2F7D77108,name=\"system\",attrs=\"RequiredPartition\"\nstart=%d,size=%d,type=0FC63DAF-8483-4772-8E79-3D69D8477DE4,uuid=FA07BA52-8976-4D4F-80E2-67D913FA5008,name=\"data\"\n", arm.sector, (1<<20)/arm.sector, (128<<10)/arm.sector, (12<<20)/arm.sector, (128<<10)/arm.sector)
		cmd := exec.Command(tool, "--sector-size", fmt.Sprint(arm.sector), "--no-reread", "--no-tell-kernel", raw)
		cmd.Stdin = strings.NewReader(script)
		if out, e := cmd.CombinedOutput(); e != nil {
			t.Fatalf("sfdisk create: %v %s", e, out)
		}
		f, e = os.OpenFile(raw, os.O_RDWR, 0600)
		if e != nil {
			t.Fatal(e)
		}
		for i, off := range []int64{1 << 20, 12 << 20} {
			p := source[i*(128<<10) : (i+1)*(128<<10)]
			if n, e := f.WriteAt(p, off); e != nil || n != len(p) {
				t.Fatal("payload", e)
			}
		}
		if e = f.Sync(); e != nil {
			t.Fatal(e)
		}
		var regions int64
		if e = volDataRegions(f, arm.size, func(off, n int64) error {
			regions += n
			if regions > 2<<20 {
				return fmt.Errorf("non-sparse fixture; refusing full scan")
			}
			return nil
		}); e != nil {
			t.Fatal(e)
		}
		native, e := OpenStore(filepath.Join(dir, "store"))
		if e != nil {
			t.Fatal(e)
		}
		root, e := native.VolumeImportFile(raw, VolumeGeometry{Block: 4096, Fanout: 64})
		if e != nil {
			t.Fatal(e)
		}
		v, e := native.VolumeOpenReader(root.Volume, root.Gen)
		if e != nil {
			t.Fatal(e)
		}
		cr := &counted1697{ReaderAt: v}
		parsed, e := parseGPT1697(cr, arm.size, arm.sector, 16<<20)
		if e != nil {
			t.Fatal(e)
		}
		direct, e := parseGPT1697(f, arm.size, arm.sector, 16<<20)
		if e != nil || !reflect.DeepEqual(parsed, direct) {
			t.Fatal("native and raw layout", e)
		}
		if len(parsed.Entries) != 2 || parsed.Entries[0].Attributes != 1 || parsed.Entries[0].Name != "system" || parsed.Entries[1].Name != "data" {
			t.Fatal("external attributes/names", parsed)
		}
		dump, e := exec.Command(tool, "--sector-size", fmt.Sprint(arm.sector), "--json", raw).Output()
		if e != nil {
			t.Fatal(e)
		}
		var j struct {
			Partitiontable struct {
				ID         string
				SectorSize int64 `json:"sectorsize"`
				Partitions []struct {
					Start, Size      int64
					Type, UUID, Name string
				}
			}
		}
		if e = json.Unmarshal(dump, &j); e != nil {
			t.Fatal(e)
		}
		if !strings.EqualFold(j.Partitiontable.ID, parsed.Disk) || j.Partitiontable.SectorSize != arm.sector || len(j.Partitiontable.Partitions) != len(parsed.Entries) {
			t.Fatal("sfdisk exact")
		}
		for i, p := range parsed.Entries {
			z := j.Partitiontable.Partitions[i]
			if z.Start*arm.sector != p.Start || z.Size*arm.sector != p.Length || !strings.EqualFold(z.Type, p.Type) || !strings.EqualFold(z.UUID, p.GUID) || z.Name != p.Name {
				t.Fatal("external layout disagreement")
			}
			payload := make([]byte, p.Length)
			if n, e := v.ReadAt(payload, p.Start); e != nil || int64(n) != p.Length || !bytes.Equal(payload, source[i*(128<<10):(i+1)*(128<<10)]) {
				t.Fatal("partition body")
			}
		}
		t.Logf("inspect1697 sector=%d logical=%d extent_data=%d inspected_bytes=%d partitions=%d native_root=%x", arm.sector, arm.size, regions, cr.bytes, len(parsed.Entries), root.Commitment())
		nr := &counted1697{ReaderAt: v}
		actual, e := imageGPTInspectReader(nr, arm.size, arm.sector, 16<<20)
		if e != nil {
			t.Fatal(e)
		}
		if actual.Size != parsed.Size || actual.Sector != parsed.Sector || actual.First != parsed.First || actual.Last != parsed.Last || actual.Disk != parsed.Disk || actual.Count != parsed.Count || actual.EntryBytes != parsed.EntryBytes || len(actual.Entries) != len(parsed.Entries) {
			t.Fatal("native parser geometry")
		}
		for i, row := range actual.Entries {
			p := parsed.Entries[i]
			if row.Index != p.Index || row.Start != p.Start || row.Length != p.Length || row.Type != p.Type || row.GUID != p.GUID || row.Name != p.Name || row.Attributes != fmt.Sprintf("0x%016x", p.Attributes) {
				t.Fatal("native exact row", row, p)
			}
		}
		api, e := native.ImageGPTInspect(root.Volume, root.Gen, arm.sector, 16<<20)
		if e != nil || api.Volume != root.Volume || api.Generation != root.Gen || api.Commitment != fmt.Sprintf("%x", root.Commitment()) || !reflect.DeepEqual(api.Entries, actual.Entries) {
			t.Fatal("native generation-bound inspection", e)
		}
		t.Logf("inspect1702 sector=%d logical=%d reference_read=%d native_read=%d exact_commitment=%s", arm.sector, arm.size, cr.bytes, nr.bytes, api.Commitment)
		for _, at := range []int64{arm.sector + 16, arm.size - arm.sector + 16, 2*arm.sector + 64} {
			if _, e := imageGPTInspectReader(flip1697{ReaderAt: v, at: at}, arm.size, arm.sector, 16<<20); e == nil {
				t.Fatal("native CRC control")
			}
		}
		if _, e := imageGPTInspectReader(v, arm.size, arm.sector, 4096); e == nil {
			t.Fatal("native budget")
		}

		// Verify inspection is explicitly budgeted, not a guessed absence.
		if _, e := parseGPT1697(v, arm.size, arm.sector, 4096); e == nil {
			t.Fatal("budget")
		}
		// Independent corruption controls operate on a temporary read view only.
		for _, at := range []int64{arm.sector + 16, arm.size - arm.sector + 16, 2*arm.sector + 64} {
			if _, e := parseGPT1697(flip1697{ReaderAt: v, at: at}, arm.size, arm.sector, 16<<20); e == nil {
				t.Fatal("unverified table accepted", at)
			}
		}
		v.Close()
		f.Close()
		vr, e := native.Verify(true)
		if e != nil || !vr.OK() {
			t.Fatal("native deep", e, vr.Issues)
		}
		native.Close()
		cli := exec.Command(os.Args[0], "-test.run=^TestBacklogNativeGPTInspectCLI1702$", "--", "gpt-inspect", "-store", filepath.Join(dir, "store"), "-gen", fmt.Sprint(root.Gen), "-sector-bytes", fmt.Sprint(arm.sector), root.Volume)
		cli.Env = append(os.Environ(), "ZEROS3_GPT_INSPECT_CLI_1702=1")
		b, e := cli.CombinedOutput()
		if e != nil {
			t.Fatalf("CLI %v %s", e, b)
		}
		var got imageGPTInspection
		if e = json.Unmarshal(b, &got); e != nil || !reflect.DeepEqual(got, api) {
			t.Fatalf("CLI result %v %s", e, b)
		}
	}
}
func TestBacklogNativeGPTInspectCLI1702(t *testing.T) {
	if os.Getenv("ZEROS3_GPT_INSPECT_CLI_1702") != "1" {
		return
	}
	for i, a := range os.Args {
		if a == "--" {
			runImage(os.Args[i+1:])
			os.Exit(0)
		}
	}
	t.Fatal("missing args")
}
