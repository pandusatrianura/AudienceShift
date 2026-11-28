package main

import (
	"fmt"
	"runtime"
)

var (
	Version   = "v2.1.0"
	GitCommit = "dev"
	BuildDate = "2026-11-28"
)

func printVersion() {
	fmt.Printf("AudienceShift Webhook Studio & Tunnel %s (%s, built %s) %s/%s\n",
		Version, GitCommit, BuildDate, runtime.GOOS, runtime.GOARCH)
}
