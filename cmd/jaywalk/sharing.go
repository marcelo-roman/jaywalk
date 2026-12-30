package main

import (
	"errors"
	"log/slog"

	"github.com/marcelo-roman/jaywalk/internal/clipboard"
	"github.com/marcelo-roman/jaywalk/internal/config"
	"github.com/marcelo-roman/jaywalk/internal/share"
)

func shareRules(cfg *config.Config) share.Rules {
	folder := config.Expand(cfg.Share.Folder)
	if folder == "" {
		folder = downloads()
	}
	return share.Rules{Clipboard: cfg.Share.SharesClipboard(), Files: cfg.Share.TakesFiles(), Folder: folder}
}

func newNode(cfg *config.Config, server bool, ended func(share.Transfer), log *slog.Logger) *share.Node {
	board, err := clipboard.New()
	if err != nil {
		if !errors.Is(err, clipboard.ErrUnsupported) {
			log.Warn("the clipboard is not shared", "err", err)
		}
		board = nil
	}
	return share.NewNode(share.Options{
		Name: cfg.ScreenName(), Server: server, Rules: shareRules(cfg), Board: board, Ended: ended, Log: log,
	})
}
