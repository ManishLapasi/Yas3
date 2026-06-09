package yas3

import (
	"yas/types"
	"encoding/xml"
)

type Buckets struct {
	Buckets []types.Bucket	`xml:"Bucket"`
}

type Owner struct {
    ID          string `xml:"ID"`
    DisplayName string `xml:"DisplayName"`
}

type ListAllMyBucketsResult struct {
	XMLName xml.Name	`xml:"ListAllMyBucketsResultstruct"`
	Xmlns	string		`xml:"xmnls,attr"`
	Owner 	Owner		`xml:"Owner"`
	Buckets []types.Bucket `xml:"Buckets"` 
}
