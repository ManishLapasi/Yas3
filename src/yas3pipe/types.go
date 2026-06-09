package yas3pipe

import (
	"encoding/xml"
	"yas3/types"
)

type Buckets struct {
	Buckets []types.Bucket	`xml:"Bucket"`
}

type Owner struct {
    ID          string `xml:"ID"`
    DisplayName string `xml:"DisplayName"`
}

type ListAllMyBucketsResult struct {
	XMLName xml.Name	`xml:"ListAllMyBucketsResult"`
	Xmlns	string		`xml:"xmlns,attr"`
	Owner 	Owner		`xml:"Owner"`
	Buckets Buckets `xml:"Buckets"` 
}

type ListBucketResult struct {
    XMLName        xml.Name          `xml:"ListBucketResult"`
    Xmlns          string            `xml:"xmlns,attr"`
    Name           string            `xml:"Name"`
    Prefix         string            `xml:"Prefix"`
    Delimiter      string            `xml:"Delimiter,omitempty"`
    KeyCount       int               `xml:"KeyCount"`
    MaxKeys        int               `xml:"MaxKeys"`
    IsTruncated    bool              `xml:"IsTruncated"`
    Contents       []ObjectXML       `xml:"Contents"`
    CommonPrefixes []CommonPrefixXML `xml:"CommonPrefixes"`
}

type ObjectXML struct {
    Key          string `xml:"Key"`
    LastModified string `xml:"LastModified"`
    ETag         string `xml:"ETag"`
    Size         int64  `xml:"Size"`
    StorageClass string `xml:"StorageClass"`
}

type CommonPrefixXML struct {
    Prefix string `xml:"Prefix"`
}
