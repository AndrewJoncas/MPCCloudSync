//go:build !demo

package main

import (
	"errors"

	"github.com/andrewjoncas/mpccloudsync/internal/app"
	"github.com/andrewjoncas/mpccloudsync/internal/ui"
)

func demoSetup(*app.Options) error {
	return errors.New("this build has no demo: go run -tags demo ./cmd/mpccloudsyncd --demo")
}

func demoPage(*ui.UI) {}
