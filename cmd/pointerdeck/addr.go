package main

import (
	"strings"
	"time"

	"github.com/marcelo-roman/pointerdeck/internal/config"
)

const (
	defaultHomeHotkey = "ctrl+alt+f12"
	defaultReconnect  = 2 * time.Second
)

func listenAddr(flagValue, cfgValue string) string {
	if flagValue != "" {
		return withPort(flagValue)
	}
	if cfgValue != "" {
		return withPort(cfgValue)
	}
	return ":" + config.DefaultPort
}

func dialAddr(addr string) string {
	if addr == "" || strings.EqualFold(addr, "auto") {
		return addr
	}
	return withPort(addr)
}

func withPort(addr string) string {
	if strings.HasPrefix(addr, ":") {
		return addr
	}
	if strings.Count(addr, ":") == 0 {
		return addr + ":" + config.DefaultPort
	}
	return addr
}

func orElse(v, fallback string) string {
	if v == "" {
		return fallback
	}
	return v
}
