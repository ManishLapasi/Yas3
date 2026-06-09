package yas3pipe

import (
	"encoding/xml"
	"log/slog"
	"net/http"
	"sort"
	"strings"
	"yas3/types"
)

func EncodeBucketsResponse(w http.ResponseWriter, buckets []types.Bucket) error {
	slog.Info("Buckets", "buckets", buckets)
	result := ListAllMyBucketsResult{
		Xmlns:   "http://s3.amazonaws.com/doc/2006-03-01/",
		Owner:   Owner{ID: "yas", DisplayName: "yas"},
		Buckets: Buckets{Buckets: buckets},
	}

	w.Header().Set("Content-Type", "application/xml")
	w.WriteHeader(http.StatusOK)

	if _, err := w.Write([]byte(xml.Header)); err != nil {
		return err
	}
	return xml.NewEncoder(w).Encode(result)
}

func EncodeCreateBucketsResponse(w http.ResponseWriter, bucket string) {
	slog.Info("Bucket", "bucket", bucket)
	w.Header().Set("Location", "/"+bucket)
	w.WriteHeader(http.StatusOK)
}

func EncodeObjectsResponse(w http.ResponseWriter, files []types.File, bucket string, prefix string, delimiter string) error {
	slog.Info("Objects info", "bucket", bucket, "prefix", prefix, "delimiter", delimiter)
	var contents []ObjectXML
	folderSet := make(map[string]bool)
	for _, f := range files {
		remainder := strings.TrimPrefix(f.Name, prefix)
		if delimiter != "" {
			if idx := strings.Index(remainder, delimiter); idx >= 0 {
				commonPrefix := prefix + remainder[:idx+len(delimiter)]
				folderSet[commonPrefix] = true
			}
		}
		contents = append(contents, ObjectXML{
			Key: f.Name,
			LastModified: f.CreatedAt.UTC().Format("2006-01-02T15:04:05.000Z"),
			ETag: "whatever",
			Size: f.Size,
			StorageClass: "STANDARD",
		})
	}
	folders := make([]string, 0, len(folderSet))
	for k := range folderSet {
		folders = append(folders, k) 
	}
	sort.Strings(folders)
	var commonPrefixes []CommonPrefixXML
	for _, f := range folders {
		commonPrefixes = append(commonPrefixes, CommonPrefixXML{Prefix: f})
	}
	result := ListBucketResult{
        Xmlns:          "http://s3.amazonaws.com/doc/2006-03-01/",
        Name:           bucket,
        Prefix:         prefix,
        Delimiter:      delimiter,
        KeyCount:       len(contents) + len(commonPrefixes),
        MaxKeys:        1000,
        IsTruncated:    false,
        Contents:       contents,
        CommonPrefixes: commonPrefixes,
    }

    w.Header().Set("Content-Type", "application/xml")
    w.WriteHeader(http.StatusOK)
    if _, err := w.Write([]byte(xml.Header)); err != nil {
        return err
    }
    return xml.NewEncoder(w).Encode(result)
}
