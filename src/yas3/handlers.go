package yas3

import (
	"encoding/xml"
	"log/slog"
	"net/http"
	"yas/types"
)

func EncodeBucketsResponse(w http.ResponseWriter, buckets []types.Bucket) error {
	slog.Info("Buckets", "buckets", buckets)
	result := ListAllMyBucketsResult{
		Xmlns:   "http://s3.amazonaws.com/doc/2006-03-01/",
		Owner:   Owner{ID: "yas", DisplayName: "yas"},
		Buckets: buckets,
	}

	w.Header().Set("Content-Type", "application/xml")
	w.WriteHeader(http.StatusOK)

	if _, err := w.Write([]byte(xml.Header)); err != nil {
		return err
	}
	return xml.NewEncoder(w).Encode(result)
}
