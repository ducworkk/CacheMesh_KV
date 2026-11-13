package main

import (
	"fmt"
	"os"
)

const appVersion = "0.9.4"

func main() {
	fmt.Printf("%s v%s (pid=%d)\n", "CacheMesh_KV", appVersion, os.Getpid())
}
