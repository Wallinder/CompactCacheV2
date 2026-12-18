package compact

// RootFile represents ArcGIS tile service metadata in root.json.
// ResourceInfo.CacheInfo.StorageInfo.PacketSize is measured in tiles.
type RootFile struct {
	CurrentVersion     float64       `json:"currentVersion"`
	Name               string        `json:"name"`
	CopyrightText      string        `json:"copyrightText"`
	Capabilities       string        `json:"capabilities"`
	Type               string        `json:"type"`
	TileMap            string        `json:"tileMap"`
	DefaultStyles      string        `json:"defaultStyles"`
	Tiles              []string      `json:"tiles"`
	ExportTilesAllowed bool          `json:"exportTilesAllowed"`
	InitialExtent      InitialExtent `json:"initialExtent"`
	FullExtent         FullExtent    `json:"fullExtent"`
	MinScale           float64       `json:"minScale"`
	MaxScale           float64       `json:"maxScale"`
	TileInfo           TileInfo      `json:"tileInfo"`
	Maxzoom            int           `json:"maxzoom"`
	MinLOD             int           `json:"minLOD"`
	MaxLOD             int           `json:"maxLOD"`
	ResourceInfo       ResourceInfo  `json:"resourceInfo"`
}

type InitialExtent struct {
	Xmin             float64         `json:"xmin"`
	Ymin             float64         `json:"ymin"`
	Xmax             float64         `json:"xmax"`
	Ymax             float64         `json:"ymax"`
	SpatialReference InitialExtentSR `json:"spatialReference"`
}

type InitialExtentSR struct {
	Wkid       int `json:"wkid"`
	LatestWkid int `json:"latestWkid"`
}

type FullExtent struct {
	Xmin             float64      `json:"xmin"`
	Ymin             float64      `json:"ymin"`
	Xmax             float64      `json:"xmax"`
	Ymax             float64      `json:"ymax"`
	SpatialReference FullExtentSR `json:"spatialReference"`
}

type FullExtentSR struct {
	Wkid       int `json:"wkid"`
	LatestWkid int `json:"latestWkid"`
}

type TileInfo struct {
	Rows             int            `json:"rows"`
	Cols             int            `json:"cols"`
	Dpi              int            `json:"dpi"`
	Format           string         `json:"format"`
	Origin           TileInfoOrigin `json:"origin"`
	SpatialReference TileInfoSR     `json:"spatialReference"`
	Lods             []TileInfoLods `json:"lods"`
}

// TileInfoOrigin is the upper-left origin in map coordinates.
type TileInfoOrigin struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

type TileInfoSR struct {
	Wkid       int `json:"wkid"`
	LatestWkid int `json:"latestWkid"`
}

// TileInfoLods describes one level of detail in the tile grid.
type TileInfoLods struct {
	Level      int     `json:"level"`
	Resolution float64 `json:"resolution"`
	Scale      float64 `json:"scale"`
}

type ResourceInfo struct {
	StyleVersion    int       `json:"styleVersion"`
	TileCompression string    `json:"tileCompression"`
	CacheInfo       CacheInfo `json:"cacheInfo"`
}

type CacheInfo struct {
	StorageInfo StorageInfo `json:"storageInfo"`
}

type StorageInfo struct {
	PacketSize    int    `json:"packetSize"`
	StorageFormat string `json:"storageFormat"`
}
