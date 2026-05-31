package main

type Config struct {
	Hostname string
	Port int
	Store string
	Chunksize int
	MaxConcurrency int
}

type Metadata struct {
	Name string `json:"name"`
	Version string `json:"version"`
}

type Server struct {
	metadata Metadata 
	config Config
}
