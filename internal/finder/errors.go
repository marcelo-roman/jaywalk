package finder

import "errors"

var (
	ErrNobody = errors.New("no Jaywalk server answered on this network")
	ErrMany   = errors.New("several servers answered, choose one")
)
