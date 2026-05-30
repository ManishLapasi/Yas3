package main

import (
	"strings"
	"bufio"
	"fmt"
	"strconv"
	"os"
)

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
			case "chunksize":
				parsedVal, err := strconv.ParseInt(strings.TrimSpace(val), 10, 0)
				if err != nil {
					return Config{}, fmt.Errorf("Error while parsing key %v", key)
				}
				config.Chunksize = int(parsedVal)
			case "store":
				config.Store = strings.TrimSpace(val)
				if _, err := os.Stat(val); os.IsNotExist(err) {
					return Config{}, fmt.Errorf("Error - no such location %v", val)
				}
			case "maxconcurrency":
				parsedVal, err := strconv.ParseInt(strings.TrimSpace(val), 10, 0)
				if err != nil {
					return Config{}, fmt.Errorf("Error while parsing key %v", key)
				}
				config.MaxConcurrency = int(parsedVal)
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
