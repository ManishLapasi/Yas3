package utils

import (
	"log/slog"
	"strings"
	"yas3/types"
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
	bucket, key := "", ""
	if p != "" {
		idx := strings.Index(p, "/")
		if idx == -1 {
			bucket = p
		} else {
			bucket, key = p[:idx], p[idx+1:]
		}
	}
	slog.Info("Bucket and Key", "bucket", bucket, "key", key)
	return bucket, key 
}


