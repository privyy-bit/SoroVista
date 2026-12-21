package decode_test

import (
	"encoding/json"
	"fmt"

	"github.com/sorotrail/sorovista/internal/decode"
)

func ExampleRender() {
	raw := json.RawMessage(`{"symbol":"transfer"}`)
	fmt.Println(decode.Render(raw))
	// Output:
	// transfer
}
