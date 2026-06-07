package server 

import (
	"yas/types"
)

type Server struct {
	Metadata types.Metadata 
	Config types.Config
	ConcurrencyConfig types.ConcurrencyConfig
}
