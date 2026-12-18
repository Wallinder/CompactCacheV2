# CompactCacheV2

Read individual map tiles from [Esri Compact Cache V2 bundles](https://github.com/Esri/raster-tiles-compactcache/blob/master/CompactCacheV2.md) in Go. The library returns the bytes stored in the bundle, so callers can serve a JPEG, PNG or compressed vector tile without re-encoding it.

Requires Go 1.22 or newer. The library uses only the standard library.

## Read a tile

From an existing Go module, install the package with `go get github.com/Wallinder/CompactCacheV2`.

Pass the directory that contains the level folders. For example, if a bundle is at `sample_cache/_alllayers/L01/R0000C0000.bundle`, use `sample_cache/_alllayers` as the tile directory.

```go
package main

import (
	"errors"
	"fmt"

	compact "github.com/Wallinder/CompactCacheV2"
)

func main() {
	defer compact.CloseBundles()

	q := compact.TileQuery{Z: 1, Y: 0, X: 1}
	tile, err := q.GetCompactCache(compact.DefaultPacketSize, "sample_cache/_alllayers")
	switch {
	case errors.Is(err, compact.ErrEmpty):
		fmt.Println("No tile at this position")
	case err != nil:
		fmt.Println(err)
	default:
		fmt.Printf("Read %d bytes\n", len(tile))
	}
}
```

`Z` is the level, `Y` the row and `X` the column. Rows increase downward and columns increase to the right from the top-left corner. Use absolute tile coordinates within the level. The reader finds the bundle and the row-major index entry.

The packet size is the **number of tiles per side of a bundle**. The standard value is 128. If you have [ArcGIS tile service metadata](https://developers.arcgis.com/rest/services-reference/enterprise/vector-tile-service.htm), decode it into `compact.RootFile` with `encoding/json` and use `root.ResourceInfo.CacheInfo.StorageInfo.PacketSize`. The pixel dimensions of one tile are separate.

## Handle errors

Check errors with `errors.Is`. On error, the returned byte slice is nil.

| Error | Meaning |
| --- | --- |
| `compact.ErrEmpty` | The index entry has size zero. |
| `os.ErrNotExist` | The requested bundle or directory does not exist. |
| `compact.ErrInvalidQuery` | A coordinate is negative, the query is nil, or the packet size is invalid or disagrees with the index. |
| `compact.ErrInvalidBundle` | The V2 header is inconsistent or a tile points into the header or index. |
| `io.ErrUnexpectedEOF` | The file ends before the header, index or requested tile is complete. |

## File lifetime and compatibility

Concurrent reads share up to 32 open bundles. The reader caches indexes up to 128 KiB each and reads individual entries from larger indexes. Returned tile bytes belong to the caller.

Treat open bundles as read-only. Before replacing files, stop new queries and call `compact.CloseBundles()`. It waits for current reads and releases the shared files and indexes. Later queries reopen them.

**Upgrading from the original reader** — `GetCompactCache` and `ErrEmpty` are unchanged. Truncated data now produces an error. In the metadata types, extent coordinates, origin coordinates and map scales now use `float64` to preserve fractional values. Convert typed integer variables with `float64(value)` when assigning to those fields.

## Development

```sh
go test ./...
go vet ./...
go test -race ./...
go test -run '^$' -bench BenchmarkReadTile -benchmem
```

The default tests generate their own bundles. The benchmark measures repeated reads of a 4 KiB tile from an already open bundle. The race detector needs a supported C compiler.

To compare all 21 tiles in [Esri's sample cache](https://github.com/Esri/raster-tiles-compactcache) with the original JPEGs, run the following from this repository in Bash.

```bash
git clone https://github.com/Esri/raster-tiles-compactcache.git ../raster-tiles-compactcache
ESRI_SAMPLE_DIR=../raster-tiles-compactcache go test -run '^TestEsriSamples$' -v
```

In PowerShell, set `$env:ESRI_SAMPLE_DIR = "../raster-tiles-compactcache"` before running `go test -run '^TestEsriSamples$' -v`.
