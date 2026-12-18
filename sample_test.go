package compact_test

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	compact "github.com/Wallinder/CompactCacheV2"
)

// The upstream samples pair each bundled tile with its original JPEG.
// Keep the normal test suite self-contained and never download data here.
func TestEsriSamples(t *testing.T) {
	root := os.Getenv("ESRI_SAMPLE_DIR")
	if root == "" {
		t.Skip("set ESRI_SAMPLE_DIR to an Esri/raster-tiles-compactcache checkout")
	}
	defer compact.CloseBundles()
	dir := filepath.Join(root, "sample_cache", "_alllayers")
	for z := 0; z <= 2; z++ {
		for y := 0; y < 1<<z; y++ {
			for x := 0; x < 1<<z; x++ {
				q := compact.TileQuery{Z: z, Y: y, X: x}
				name := fmt.Sprintf("sample_tiles/L%02d/%d/%d.jpg", z, y, x)
				want, err := os.ReadFile(filepath.Join(root, name))
				if err != nil {
					t.Fatal(err)
				}
				got, err := q.GetCompactCache(compact.DefaultPacketSize, dir)
				if err != nil {
					t.Fatalf("%s: %v", name, err)
				}
				if !bytes.Equal(got, want) {
					t.Errorf("tile differs from %s", name)
				}
			}
		}
	}
}
