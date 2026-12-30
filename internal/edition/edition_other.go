//go:build !windows

package edition

import "errors"

func FamilyName() string { return "" }

func Starts() (bool, error) { return false, errors.ErrUnsupported }

func Start(bool) (bool, error) { return false, errors.ErrUnsupported }
