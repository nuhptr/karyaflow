package main

import "github.com/nuhptr/karyaflow/backend/app/bootstrap"

/**
 * main is the local development entrypoint; it delegates to the shared
 * bootstrap package so `go run ./app` behaves exactly like production.
 */
func main() {
	bootstrap.Run()
}
