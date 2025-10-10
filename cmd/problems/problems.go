// Package main contains entry to problems application
package main

import (
	"log/slog"
)

func main() {
	version := "0.1"
	slog.Info("Starting problems", "version", version)
}
