package main

import "github.com/nuhptr/karyaflow/backend/app/bootstrap"

/**
 * main is the Vercel Go entrypoint (cmd/api/main.go); it delegates to the
 * shared bootstrap package so deployment matches local development.
 */
func main() {
	bootstrap.Run()
}
