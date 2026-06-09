package utils

import (
	"strings"
	"yas/types"

	"gopkg.in/ini.v1"
)

func ReadSection[T types.ReadableFromIni](cfgFile string, section string) (T, error) {
	var t T
	cfg, err := ini.Load(cfgFile)
	if err != nil {
		return t, err
	}
    err = cfg.Section(section).MapTo(&t)
    return t, err
}

func GetBucketAndKey(input string) (string, string) {
	p := strings.TrimPrefix(input, "/")
	if p == "" {
		return "", "" 
	}
	idx := strings.Index(p, "/")
	if idx == -1 {
		return p, ""
	}
	return p[:idx], p[idx+1:]
}


