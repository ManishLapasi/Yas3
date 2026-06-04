package main

import (
	"time"

	"github.com/google/uuid"
)

type Config struct {
	Host string `json:"host" ini:"host"`
	Port int `json:"port" ini:"port"`
	Store string `json:"store" ini:"store"`
	Chunksize int `json:"chunksize" ini:"chunksize"`
	MaxConcurrency int `json:"maxconcurrency" ini:"maxconcurrency"`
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

type ReadableFromIni interface {
	Config | DBConfig
}

type Metadata struct {
	Name string `json:"name"`
	Version string `json:"version"`
}

type Server struct {
	metadata Metadata 
	config Config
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
	filename string
	chunkindex int
	chunkname string
	chunkpath string
	chunksize int
	checksum uint64 
}
