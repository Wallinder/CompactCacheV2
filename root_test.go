package compact

import (
	"encoding/json"
	"testing"
)

func TestRootFileFractionalValues(t *testing.T) {
	const metadata = `{
		"initialExtent": {"xmin": -12.75, "ymin": 0.5, "xmax": 10.25, "ymax": 20.75},
		"fullExtent": {"xmin": -180.5, "ymin": -90.25, "xmax": 180.5, "ymax": 90.25},
		"minScale": 591657527.59, "maxScale": 1128.497,
		"tileInfo": {
			"rows": 256, "cols": 256,
			"origin": {"x": -20037508.342789, "y": 20037508.342789},
			"lods": [{"level": 1, "resolution": 78271.517, "scale": 295828763.795}]
		},
		"resourceInfo": {"cacheInfo": {"storageInfo": {"packetSize": 128}}}
	}`
	var root RootFile
	if err := json.Unmarshal([]byte(metadata), &root); err != nil {
		t.Fatal(err)
	}
	if root.InitialExtent.Xmin != -12.75 || root.FullExtent.Ymax != 90.25 ||
		root.TileInfo.Origin.X != -20037508.342789 || len(root.TileInfo.Lods) != 1 ||
		root.TileInfo.Lods[0].Scale != 295828763.795 || root.MaxScale != 1128.497 {
		t.Errorf("fractional metadata lost: %+v", root)
	}
	if root.TileInfo.Rows != 256 || root.ResourceInfo.CacheInfo.StorageInfo.PacketSize != DefaultPacketSize {
		t.Fatal("incorrect pixel or packet dimensions")
	}
}
