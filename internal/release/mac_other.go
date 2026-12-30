//go:build !darwin

package main

import (
	"context"
	"errors"
	"time"
)

func holdMac(context.Context) (func() (time.Duration, error), error) {
	return nil, errors.New("the full checks run on a Mac")
}
