//go:build !linux

package game

import "time"

type walkThread struct{}

func (*walkThread) close()            {}
func (*walkThread) sample() walkClock { return walkClock{at: time.Now()} }
