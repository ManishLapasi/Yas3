package types 

import (
	"sync/atomic"
	"time"

	"github.com/google/uuid"
)

type Mode string

const (
	DefaultMode	Mode = "default"
	S3Mode		Mode = "s3"
)

type Config struct {
	Host string `json:"host" ini:"host"`
	Port int `json:"port" ini:"port"`
	Mode Mode `json:"mode" ini:"mode"`
	Chunksize int `json:"chunksize" ini:"chunksize"`
}

type DBConfig struct {
	Host string `json:"host" ini:"host"`
	Port int `json:"port" ini:"port"`	
	Username string `json:"username" ini:"username"`
	Password string `json:"password" ini:"password"`
	Database string `json:"database" ini:"database"`
	MaxOpenConnections int `json:"maxopenconnections" ini:"maxopenconnections"`  
	MaxIdleConnections int `json:"maxidleconnections" ini:"maxidleconnections"`
	ConnectionLifetimeInMinutes int `json:"connectionlifetimeinminutes" ini:"connectionlifetimeinminutes"`
}

type ConcurrencyConfig struct {
	MaxGlobalConcurrentWorkers int `json:"maxglobalconcurrentworkers" ini:"maxglobalconcurrentworkers"`
	MaxUploadConcurrency int `json:"maxuploadconcurrency" ini:"maxuploadconcurrency"`
	MaxDownloadConcurrencyPerFile int `json:"maxdownloadconcurrencyperfile" ini:"maxdownloadconcurrencyperfile"`
}

type StoreManager struct {
	Stores []string `json:"stores" ini:"stores"`
	Seed atomic.Int64 `json:"seed" ini:"seed"`
}

type ReadableFromIni interface {
	Config | DBConfig | ConcurrencyConfig | StoreManager
}

type Metadata struct {
	Name string `json:"name"`
	Version string `json:"version"`
}

type Server struct {
	metadata Metadata
	Config Config
	ConcurrencyConfig ConcurrencyConfig
}

type Bucket struct {
	Name string `json:"name"`
	CreationDate time.Time `json:"creationDate"`
}

type File struct {
	FileId uuid.UUID `json:"fileId"`
	Name string `json:"name"`
	Size int64 `json:"size"`
	NumChunks int `json:"numChunks"`
	Status string `json:"status"`
	CreatedAt time.Time `json:"createdAt"`
}

type Chunk struct {
	FileId uuid.UUID `json:"fileId"`
	ChunkIndex int `json:"chunkIndex"`
	StoreLoc string `json:"storeLoc"`
	ChunkSize int `json:"chunkSize"`
	Checksum uint64 `json:"checksum"`
}
