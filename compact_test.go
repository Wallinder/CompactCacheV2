package compact

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"math"
	"os"
	"path/filepath"
	"testing"
)

// A small, two-by-two index keeps the record positions explicit. The six
// bytes of tile data start immediately after the legacy four-byte length.
func testBundle() []byte {
	data := make([]byte, 106)
	binary.LittleEndian.PutUint32(data[0:], 3)
	binary.LittleEndian.PutUint32(data[4:], 4)
	binary.LittleEndian.PutUint32(data[12:], 5)
	binary.LittleEndian.PutUint32(data[60:], 32)
	data[64] = 42               // A nonzero offset with zero size is still empty.
	data[80], data[85] = 100, 6 // row 1, column 0
	data[96] = 6
	copy(data[100:], "tile42")
	return data
}

func writeBundle(t testing.TB, dir, path string, data []byte) {
	t.Helper()
	name := filepath.Join(dir, path)
	t.Cleanup(func() {
		if err := CloseBundles(); err != nil {
			t.Error(err)
		}
	})
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, data, 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestReadTile(t *testing.T) {
	for _, tc := range []struct {
		query TileQuery
		path  string
	}{
		{TileQuery{Z: 3, Y: 1, X: 0}, "L03/R0000C0000.bundle"},
		{TileQuery{Z: 12, Y: 0xabd, X: 0xdee}, "L12/R0abcC0dee.bundle"},
		{TileQuery{Z: 21, Y: 0x10001, X: 0xabcde}, "L21/R10000Cabcde.bundle"},
	} {
		dir := t.TempDir()
		writeBundle(t, dir, tc.path, testBundle())
		got, err := tc.query.GetCompactCache(2, dir)
		if err != nil || string(got) != "tile42" {
			t.Errorf("%s: got %q, %v", tc.path, got, err)
		}
	}
}

func TestEmptyAndMissing(t *testing.T) {
	dir := t.TempDir()
	q := TileQuery{}
	if data, err := q.GetCompactCache(2, dir); data != nil || !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("missing bundle: got %v, %v", data, err)
	}
	writeBundle(t, dir, "L00/R0000C0000.bundle", testBundle())
	if data, err := q.GetCompactCache(2, dir); data != nil || err != ErrEmpty {
		t.Fatalf("empty tile: got %v, %v", data, err)
	}
}

func TestTruncatedBundle(t *testing.T) {
	for _, length := range []int{0, 64, 84, 96, 103} {
		dir := t.TempDir()
		writeBundle(t, dir, "L01/R0000C0000.bundle", testBundle()[:length])
		q := TileQuery{Z: 1, Y: 1}
		data, err := q.GetCompactCache(2, dir)
		if data != nil || !errors.Is(err, io.ErrUnexpectedEOF) {
			t.Errorf("length %d: got %v, %v", length, data, err)
		}
	}
}

func TestOffsetBeyondFourGiB(t *testing.T) {
	dir := t.TempDir()
	data := testBundle()
	data[84] = 1 // byte 5 of the offset, giving 2^32 + 100
	writeBundle(t, dir, "L01/R0000C0000.bundle", data)
	q := TileQuery{Z: 1, Y: 1}
	if got, err := q.GetCompactCache(2, dir); got != nil || !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("offset wrapped to valid lower 32 bits: got %q, %v", got, err)
	}
}

// Simulate a tile near the top of the 40-bit range without a huge file.
type distantTile struct{}

func (distantTile) ReadAt(p []byte, off int64) (int, error) {
	if off != 0xabcdef1234 {
		return 0, io.EOF
	}
	return copy(p, "JPEG"), nil
}

func TestFullOffset(t *testing.T) {
	data, err := readTile(distantTile{}, 1<<40, 96, 0x000004abcdef1234)
	if err != nil || string(data) != "JPEG" {
		t.Fatalf("got %q, %v", data, err)
	}
}

func TestShortReadAfterIndexLoaded(t *testing.T) {
	data, err := readTile(bytes.NewReader([]byte("12345")), 10, 1, 4<<40|4)
	if data != nil || !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("got %v, %v", data, err)
	}
}

func TestInvalidQueries(t *testing.T) {
	dir := t.TempDir()
	writeBundle(t, dir, "L00/R0000C0000.bundle", testBundle())
	for _, tc := range []struct {
		q    *TileQuery
		size int
	}{
		{nil, 2}, {&TileQuery{Z: -1}, 2}, {&TileQuery{Y: -1}, 2}, {&TileQuery{X: -1}, 2},
		{&TileQuery{}, 0}, {&TileQuery{}, -1}, {&TileQuery{}, math.MaxInt},
		{&TileQuery{}, 3}, // valid packet size, but incompatible with this bundle
	} {
		if got, err := tc.q.GetCompactCache(tc.size, dir); got != nil || !errors.Is(err, ErrInvalidQuery) {
			t.Errorf("query %v, size %d: got %v, %v", tc.q, tc.size, got, err)
		}
	}
}

func TestInvalidBundle(t *testing.T) {
	for _, field := range []int{0, 4, 12, 60, 80} {
		dir := t.TempDir()
		data := testBundle()
		data[field] = 0
		writeBundle(t, dir, "L00/R0000C0000.bundle", data)
		q := TileQuery{Y: 1}
		if got, err := q.GetCompactCache(2, dir); got != nil || !errors.Is(err, ErrInvalidBundle) {
			t.Errorf("corruption at %d: got %v, %v", field, got, err)
		}
	}
}

func TestLargeIndexLastRecord(t *testing.T) {
	const size = 256
	const end = 64 + size*size*8
	data := make([]byte, end+5)
	binary.LittleEndian.PutUint32(data[0:], 3)
	binary.LittleEndian.PutUint32(data[4:], size*size)
	binary.LittleEndian.PutUint32(data[12:], 5)
	binary.LittleEndian.PutUint32(data[60:], size*size*8)
	binary.LittleEndian.PutUint64(data[end-8:], 1<<40|(end+4))
	data[end] = 1
	data[end+4] = 42
	dir := t.TempDir()
	writeBundle(t, dir, "L08/R0000C0000.bundle", data)
	q := TileQuery{Z: 8, Y: 255, X: 255}
	if got, err := q.GetCompactCache(size, dir); err != nil || !bytes.Equal(got, []byte{42}) {
		t.Fatalf("got %v, %v", got, err)
	}
}

func BenchmarkReadTile(b *testing.B) {
	dir := b.TempDir()
	const offset = 64 + 128*128*8 + 4
	data := make([]byte, offset+4096)
	binary.LittleEndian.PutUint32(data[0:], 3)
	binary.LittleEndian.PutUint32(data[4:], 128*128)
	binary.LittleEndian.PutUint32(data[12:], 5)
	binary.LittleEndian.PutUint32(data[60:], 128*128*8)
	binary.LittleEndian.PutUint64(data[64:], 4096<<40|offset)
	binary.LittleEndian.PutUint32(data[offset-4:], 4096)
	writeBundle(b, dir, "L01/R0000C0000.bundle", data)
	q := TileQuery{Z: 1}
	if _, err := q.GetCompactCache(128, dir); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := q.GetCompactCache(128, dir); err != nil {
			b.Fatal(err)
		}
	}
}
