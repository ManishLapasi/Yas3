package main

import (
	"gopkg.in/ini.v1"
)

func readSection[T ReadableFromIni](cfgFile string, section string) (T, error) {
	var t T
	cfg, err := ini.Load(cfgFile)
	if err != nil {
		return t, err
	}
    err = cfg.Section(section).MapTo(&t)
    return t, err
}
