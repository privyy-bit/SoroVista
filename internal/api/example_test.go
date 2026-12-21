package api_test

import (
	"fmt"
	"net/http"

	"github.com/sorotrail/sorovista/internal/api"
)

func ExampleEventQueryFromRequest() {
	req, err := http.NewRequest(http.MethodGet, "/events?limit=10&type=contract", nil)
	if err != nil {
		panic(err)
	}

	q, err := api.EventQueryFromRequest(req)
	if err != nil {
		panic(err)
	}

	fmt.Printf("Limit: %d\nType: %s\n", q.Limit, q.Type)
	// Output:
	// Limit: 10
	// Type: contract
}
