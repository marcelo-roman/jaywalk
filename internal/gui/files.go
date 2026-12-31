package gui

import (
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/marcelo-roman/jaywalk/internal/history"
)

type shelf uint8

const (
	allFiles shelf = iota
	receivedFiles
	sentFiles
)

const (
	idShelf      = "shelf:"
	idOpenFile   = "open file:"
	idShowFile   = "show file:"
	idClearFiles = "clear files"
	fileLine     = 60
)

func (v *view) shelved() []history.File {
	if v.shelf == allFiles {
		return v.status.Files
	}
	var out []history.File
	for _, f := range v.status.Files {
		if f.Incoming == (v.shelf == receivedFiles) {
			out = append(out, f)
		}
	}
	return out
}

func (v *view) file(id string) (history.File, bool) {
	n, err := strconv.ParseInt(id, 10, 64)
	i := slices.IndexFunc(v.status.Files, func(f history.File) bool { return f.ID == n })
	if err != nil || i < 0 {
		return history.File{}, false
	}
	return v.status.Files[i], true
}

func (v *view) drawFiles(c *canvas, b box) box {
	w := v.words
	b = v.drawFilesBar(c, b)
	for _, t := range slices.Backward(v.status.Transfers) {
		if !t.Ended.IsZero() || t.Paste {
			continue
		}
		k := card{Glyph: glyphSend, Title: fmt.Sprintf(w.Sending, v.namesOf(t), t.To), Detail: fmt.Sprintf("%d%%  ·  %s / %s", int(t.Share()*100), bytesText(t.Moved), bytesText(t.Size))}
		if t.Incoming {
			k.Glyph, k.Title = glyphReceive, fmt.Sprintf(w.Receiving, v.namesOf(t), t.From)
		} else {
			k.Width, k.Draw = v.button(push{ID: fmt.Sprint(idCancelSend, t.ID), Name: w.Cancel, Label: w.Cancel}, c)
		}
		b = v.drawCards(c, b, k)
	}
	files := v.shelved()
	if len(files) == 0 {
		return v.drawNoFiles(c, b)
	}
	line := v.px(fileLine)
	list := box{b.X, b.Y, b.W, line * len(files)}
	v.drawCard(c, list, v.theme.CardStroke)
	for i, f := range files {
		row := box{list.X, list.Y + i*line, list.W, line}
		if row.bottom() < v.body.Y-v.body.H || row.Y > v.body.bottom()+v.body.H {
			continue
		}
		v.drawFile(c, row, f)
		if i < len(files)-1 {
			c.fill(box{row.X + v.px(16), row.bottom() - 1, row.W - 2*v.px(16), 1}, 0, v.theme.Divider)
		}
	}
	b.Y += list.H + v.px(6)
	return b
}

func (v *view) drawFilesBar(c *canvas, b box) box {
	w, x, tall := v.words, b.X, v.px(32)
	for i, name := range []string{w.AllFiles, w.ReceivedOnes, w.SentOnes} {
		on := v.shelf == shelf(i)
		p := push{ID: fmt.Sprint(idShelf, i), Name: name, Label: name, Primary: on}
		if on {
			p.Name += ": " + w.On
		}
		wide := v.buttonWidth("", name)
		v.drawButton(c, p, box{x, b.Y, wide, tall})
		x += wide + v.px(6)
	}
	right := b.right()
	if len(v.status.Files) > 0 {
		right -= tall
		v.drawIcon(c, push{ID: idClearFiles, Name: w.ClearFiles, Glyph: glyphDelete}, box{right, b.Y, tall, tall})
		right -= v.px(8)
	}
	explorer := push{ID: idOpenFiles, Name: w.InExplorer + ": " + w.FilesFolder, Glyph: glyphFolder, Label: w.InExplorer}
	wide := v.buttonWidth(explorer.Glyph, explorer.Label)
	v.drawButton(c, explorer, box{right - wide, b.Y, wide, tall})
	b.Y += tall + v.px(14)
	return b
}

func (v *view) drawNoFiles(c *canvas, b box) box {
	w := v.words
	at := box{b.X, b.Y, b.W, v.px(190)}
	v.drawCard(c, at, v.theme.CardStroke)
	size := v.px(56)
	badge := box{at.X + (at.W-size)/2, at.Y + v.px(30), size, size}
	c.fill(badge, float64(size)/2, toneOf(glyphFolder).faded(0.16))
	c.write(v.letters, glyphFolder, v.icon(24), badge, toneOf(glyphFolder), center)
	c.write(v.letters, w.NoFiles, v.face(15, true), box{at.X, badge.bottom() + v.px(14), at.W, v.px(22)}, v.theme.Text, center)
	hint := shorten(v.letters, w.NoFilesHint, v.face(12, false), at.W-2*v.px(16))
	c.write(v.letters, hint, v.face(12, false), box{at.X, badge.bottom() + v.px(38), at.W, v.px(18)}, v.theme.Quiet, center)
	b.Y += at.H
	return b
}

func (v *view) drawFile(c *canvas, row box, f history.File) {
	w, side, tile := v.words, v.px(16), v.px(36)
	share := 1.0
	if f.Gone {
		share = 0.45
	}
	v.drawTinted(c, box{row.X + side, row.Y + (row.H-tile)/2, tile, tile}, fileGlyph(f), share)
	right := row.right() - side
	if !f.Gone {
		tall := v.px(32)
		right -= tall
		v.drawIcon(c, push{ID: fmt.Sprint(idShowFile, f.ID), Name: w.InExplorer + ": " + f.Name(), Glyph: glyphFolder}, box{right, row.Y + (row.H-tall)/2, tall, tall})
		if !f.Folder {
			wide := v.buttonWidth("", w.OpenIt)
			right -= wide + v.px(8)
			v.drawButton(c, push{ID: fmt.Sprint(idOpenFile, f.ID), Name: w.OpenIt + ": " + f.Name(), Label: w.OpenIt}, box{right, row.Y + (row.H-tall)/2, wide, tall})
		}
		right -= v.px(12)
	}
	x := row.X + side + tile + v.px(14)
	text := box{x, row.Y + v.px(11), right - x, v.px(20)}
	c.write(v.letters, shorten(v.letters, f.Name(), v.face(14, false), text.W), v.face(14, false), text, v.theme.Text.faded(share), left)
	from := w.SentTo
	if f.Incoming {
		from = w.ReceivedFrom
	}
	facts := []string{fmt.Sprintf(from, v.labelOf(f.With))}
	if f.Gone {
		facts = append([]string{w.FileGone}, facts...)
	}
	if f.Size > 0 {
		facts = append(facts, bytesText(f.Size))
	}
	facts = append(facts, v.dayOf(f.At, time.Now()))
	small := v.face(12, false)
	c.write(v.letters, shorten(v.letters, strings.Join(facts, "  ·  "), small, text.W), small, box{x, text.bottom(), text.W, v.px(17)}, v.theme.Quiet, left)
}

func (v *view) dayOf(at, now time.Time) string {
	at = at.In(now.Location())
	hour := at.Format("15:04")
	switch day := at.Format(time.DateOnly); day {
	case now.Format(time.DateOnly):
		return v.words.Today + " " + hour
	case now.AddDate(0, 0, -1).Format(time.DateOnly):
		return v.words.Yesterday + " " + hour
	}
	return at.Format(v.words.DayFormat) + " " + hour
}

func fileGlyph(f history.File) string {
	if f.Folder {
		return glyphFolder
	}
	switch strings.ToLower(filepath.Ext(f.Path)) {
	case ".png", ".jpg", ".jpeg", ".gif", ".bmp", ".webp", ".svg", ".heic", ".tif", ".tiff":
		return glyphPicture
	case ".mp4", ".mkv", ".mov", ".avi", ".webm", ".wmv":
		return glyphVideo
	case ".mp3", ".wav", ".flac", ".ogg", ".m4a", ".aac":
		return glyphAudio
	case ".zip", ".7z", ".rar", ".gz", ".tar", ".xz":
		return glyphArchive
	}
	return glyphFile
}
