package main

type DBConfig struct {
	Host string `json:"host" ini:"host"`
	Port int `json:"port" ini:"port"`	
	Username string `json:"username" ini:"username"`
	Password string `json:"password" ini:"password"`
	Database string `json:"database" ini:"database"`
}

type ReadableFromIni interface {
	DBConfig
}

type Metadata struct {
	Name string `json:"name"`
	Version string `json:"version"`
}

type Server struct {
	metadata Metadata 
	dbconfig DBConfig
}
