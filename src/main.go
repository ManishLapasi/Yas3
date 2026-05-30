package main

import (
	"fmt"
	"net/http"
)

func main() {
	config, err := loadConfig()
	if err != nil {
		fmt.Printf("Error while loading config %v\n", err)
		return
	}
	fmt.Println(config)
	
	s := &Server{config: config, metadata: Metadata{
		Name: "YAS (Yet Another Store)",
		Version: "0.1.0",
	}}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /", s.baseHandler)
	mux.HandleFunc("POST /upload", s.storeHandler)
	if err := http.ListenAndServe(fmt.Sprintf("%v:%v", s.config.Hostname, s.config.Port), mux); err != nil {
		fmt.Printf("Server error %v\n", err)
	}
}
