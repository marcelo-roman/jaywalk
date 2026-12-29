//go:build !windows

package clipboard

func open() (Board, error) { return nil, ErrUnsupported }
