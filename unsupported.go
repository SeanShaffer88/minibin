//go:build !windows || !amd64

package main

import "fmt"

func main() { fmt.Println("MiniBin is supported on Windows 11 x64 only.") }
