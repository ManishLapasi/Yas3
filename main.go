package main

import (
	"bufio"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Hostname string
	Port int
	Store string
}

type Server struct {
	config Config
}

func makeConfig(hashMap map[string]string) (Config, error) {
	config := Config{
		Hostname: "localhost",
		Port: 8080,
		Store: "store",
	}
	for key, val := range hashMap {
		switch key {
			case "hostname":
				config.Hostname = strings.TrimSpace(val)
			case "port":
				parsedVal, err := strconv.ParseInt(strings.TrimSpace(val), 10, 0)
				if err != nil {
					return Config{}, fmt.Errorf("Error while parsing key %v", key)
				}
				config.Port = int(parsedVal)
			case "store":
				config.Store = strings.TrimSpace(val)
				if _, err := os.Stat(val); os.IsNotExist(err) {
					return Config{}, fmt.Errorf("Error - no such location %v", val)
				}
			default:
				fmt.Printf("No key found in config, skipping %v\n", key)
			}
	}
	return config, nil
}

func loadConfig(args ...string) (Config, error) {
	if len(args) > 1 {
		return Config{}, fmt.Errorf("Invalid number of arguments to `loadEnv`")
	}
	path := ".env"
	if len(args) == 0 {
		fmt.Println("No path supplied, using default path `.env`")
	} else {
		path = args[0]
	}
	
	f, err := os.Open(path)
	if err != nil {
		return Config{}, fmt.Errorf("Error while opening file @ path %v", err)
	}
	defer f.Close()
	hashMap := make(map[string]string)
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		key, val := strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
		hashMap[key] = val
	}
	return makeConfig(hashMap)
}

func (s *Server) baseHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello there!")
}

func (s *Server) storeHandler(w http.ResponseWriter, r *http.Request) {
	reader, err := r.MultipartReader()
	if err != nil {
		http.Error(w, "Failed to read multipart", http.StatusBadRequest)
		fmt.Printf("%v\n", err)
		return
	}
	numChunks := 0
	chunkSize := 5 << 20
	buf := make([]byte, chunkSize)
	for {
		part, err := reader.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			http.Error(w, "Failed to read part", http.StatusBadRequest)
			return
		}
		for i:=0;;i++{
			n, err := io.ReadFull(part, buf)
			if err != io.EOF && err != io.ErrUnexpectedEOF && err != nil {
				http.Error(w, "Failed to read buf", http.StatusBadRequest)
				fmt.Printf("%v\n", err)
				return
			}
			if n == 0 {
				break
			}
			chunkPath := fmt.Sprintf("%v/%v.%v", s.config.Store, part.FileName(), numChunks)
			chunk, createErr := os.Create(chunkPath)
			if createErr != nil {
				http.Error(w, "Failed to create file part", http.StatusInternalServerError)
				fmt.Printf("%v\n", createErr)
				return
			} else {
				fmt.Printf("Successfully created destination chunk %v\n", chunkPath)
			}
			_, writeErr := chunk.Write(buf[:n])
			if writeErr != nil {
				http.Error(w, "Failed to write buf to chunk", http.StatusInternalServerError)
				return
			}
			chunk.Close()
			numChunks += 1
			if err == io.EOF || err == io.ErrUnexpectedEOF {
				fmt.Println("Reached end of input!")
				break
			}
		}
	}
	fmt.Fprintf(w, "Successfully uploaded file!")
}

func main() {
	fmt.Println("hello world!")
	config, err := loadConfig()
	if err != nil {
		fmt.Printf("Error while loading config %v\n", err)
		return
	}
	fmt.Println(config)
	
	s := &Server{config: config}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", s.baseHandler)
	mux.HandleFunc("POST /upload", s.storeHandler)
	if err := http.ListenAndServe(fmt.Sprintf("%v:%v", config.Hostname, config.Port), mux); err != nil {
		fmt.Printf("Server error %v\n", err)
	}
}
