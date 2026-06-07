package utils 

import (
	"gopkg.in/ini.v1"
	"yas/types"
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


