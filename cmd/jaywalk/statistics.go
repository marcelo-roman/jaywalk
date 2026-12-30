package main

import (
	"strings"

	"github.com/marcelo-roman/jaywalk/internal/i18n"
	"github.com/marcelo-roman/jaywalk/internal/stats"
)

var statisticsKey = ""

func newRecorder() *stats.Recorder {
	name, number := systemVersion()
	return stats.New(stats.NewAptabase(statisticsKey, stats.System{
		Name: name, Version: number, Language: i18n.Tag, App: strings.TrimPrefix(version(), "v"),
	}))
}
