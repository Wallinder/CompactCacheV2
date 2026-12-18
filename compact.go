// Package compact reads raw tiles from Esri Compact Cache V2 bundles.
package compact

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
)

// DefaultPacketSize is the number of tile rows and columns in a standard bundle.
const DefaultPacketSize = 128

const (
	headerSize = 64
	recordSize = 8
	offsetBits = 40
	// Keep the standard index in memory. For larger, nonstandard packets,
	// fetch individual records instead of allocating an arbitrary index.
	maxCachedIndex = DefaultPacketSize * DefaultPacketSize * recordSize
)

var (
	// ErrEmpty indicates a valid index entry with no tile.
	ErrEmpty = errors.New("EmptyTile")
	// ErrInvalidQuery indicates invalid coordinates or packet size.
	ErrInvalidQuery = errors.New("invalid tile query")
	// ErrInvalidBundle indicates inconsistent metadata or an invalid offset.
	ErrInvalidBundle = errors.New("invalid Compact Cache V2 bundle")
)

// TileQuery identifies a tile by level (Z), row (Y) and column (X).
// Row and column numbers start at the top left of the level.
type TileQuery struct {
	Z, Y, X int
}

// GetCompactCache returns the tile bytes as stored, without decoding them.
// size is the packet width in tiles, normally DefaultPacketSize. tileDir is
// the parent of the L00, L01, ... directories. See CloseBundles for cleanup.
func (tq *TileQuery) GetCompactCache(size int, tileDir string) ([]byte, error) {
	// The index length is a uint32 in the header. Check before multiplying.
	if tq == nil || tq.Z < 0 || tq.Y < 0 || tq.X < 0 || size <= 0 ||
		uint64(size) > math.MaxUint32/recordSize/uint64(size) {
		return nil, ErrInvalidQuery
	}
	if !filepath.IsAbs(tileDir) {
		var err error
		tileDir, err = filepath.Abs(tileDir)
		if err != nil {
			return nil, err
		}
	}
	key := bundleKey{dir: tileDir, level: tq.Z, row: tq.Y / size * size, col: tq.X / size * size}
	return bundles.read(key, *tq, size)
}

// Format paths only on cache misses.
type bundleKey struct {
	dir             string
	level, row, col int
}

func (key bundleKey) path() string {
	// Four hex digits is a minimum width. Large levels need more.
	return filepath.Join(key.dir, fmt.Sprintf("L%02d/R%04xC%04x.bundle", key.level, key.row, key.col))
}

type bundle struct {
	file      *os.File
	length    int64
	indexSize int64
	index     []byte
}

func openBundle(path string) (*bundle, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	b := &bundle{file: f}
	if err := b.loadIndex(); err != nil {
		f.Close()
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return b, nil
}

func (b *bundle) loadIndex() error {
	info, err := b.file.Stat()
	if err != nil {
		return err
	}
	b.length = info.Size()
	var header [headerSize]byte
	if err := readAt(b.file, header[:], 0); err != nil {
		return err
	}
	le := binary.LittleEndian
	records := int64(le.Uint32(header[4:]))
	b.indexSize = int64(le.Uint32(header[60:]))
	if le.Uint32(header[:]) != 3 || le.Uint32(header[12:]) != offsetBits/8 ||
		records == 0 || b.indexSize != records*recordSize {
		return fmt.Errorf("%w: inconsistent header", ErrInvalidBundle)
	}
	if headerSize+b.indexSize > b.length {
		return io.ErrUnexpectedEOF
	}
	if b.indexSize <= maxCachedIndex {
		b.index = make([]byte, b.indexSize)
		return readAt(b.file, b.index, headerSize)
	}
	return nil
}

func (b *bundle) read(q TileQuery, size int) ([]byte, error) {
	if b.indexSize != int64(size)*int64(size)*recordSize {
		return nil, fmt.Errorf("%w: packet size %d does not match bundle index", ErrInvalidQuery, size)
	}
	pos := int64((q.Y%size)*size+q.X%size) * recordSize
	var record uint64
	if b.index != nil {
		record = binary.LittleEndian.Uint64(b.index[pos:])
	} else {
		var raw [recordSize]byte
		if err := readAt(b.file, raw[:], headerSize+pos); err != nil {
			return nil, err
		}
		record = binary.LittleEndian.Uint64(raw[:])
	}
	return readTile(b.file, b.length, headerSize+b.indexSize, record)
}

func readTile(r io.ReaderAt, length, indexEnd int64, record uint64) ([]byte, error) {
	// Esri stores a 40-bit absolute byte offset followed by a 24-bit length.
	offset := int64(record & ((1 << offsetBits) - 1))
	size := int64(record >> offsetBits)
	if size == 0 {
		return nil, ErrEmpty
	}
	if offset < indexEnd {
		return nil, fmt.Errorf("%w: tile points into header or index", ErrInvalidBundle)
	}
	if offset+size > length {
		return nil, io.ErrUnexpectedEOF
	}
	data := make([]byte, size)
	if err := readAt(r, data, offset); err != nil {
		return nil, err
	}
	return data, nil
}

func readAt(r io.ReaderAt, buf []byte, off int64) error {
	n, err := r.ReadAt(buf, off)
	if n == len(buf) {
		return nil
	}
	if err == nil || errors.Is(err, io.EOF) {
		return io.ErrUnexpectedEOF
	}
	return err
}
