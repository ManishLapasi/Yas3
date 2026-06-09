package server 

import (
	"yas3/types"
)

type Server struct {
	Metadata types.Metadata 
	Config types.Config
	ConcurrencyConfig types.ConcurrencyConfig
}
