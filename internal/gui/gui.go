// Package gui is the window where the screens are arranged by hand.
package gui

import "context"

// Versao is shown on the window, so two machines can be compared at a glance.
var Versao = "dev"

// Estado tells the window what flit is doing right now. Whoever runs the
// keyboard sets it; the window only reads.
var Estado = func() string { return "" }

// Arranjo is the layout as the server describes it, for a client to draw. It
// is empty on the machine that owns the arrangement, which draws its own.
var Arranjo = func() string { return "" }

// Conectadas lists the screens answering right now.
var Conectadas = func() []string { return nil }

// Aviso is what is wrong that the person should know about, such as another
// server already running on the network.
var Aviso = func() string { return "" }

// Open shows the configuration window and returns when it is closed. Only one
// window exists at a time: asking again brings the open one to the front.
//
// onSave is called after the settings are written, so whoever is running the
// keyboard can pick up the change without anybody restarting anything.
func Open(ctx context.Context, configPath string, onSave func()) error {
	return open(ctx, configPath, onSave)
}
