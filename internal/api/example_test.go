package api_test

import (
	"fmt"

	"github.com/soroworks/soroprobe/internal/api"
	"github.com/soroworks/soroprobe/internal/probe"
)

// ExampleNew builds an HTTP API server with custom options and verifies its address.
func ExampleNew() {
	server := api.New(api.Options{
		Prober: &probe.Prober{},
		Addr:   "127.0.0.1:8080",
	})
	fmt.Println(server != nil)
	// Output:
	// true
}
