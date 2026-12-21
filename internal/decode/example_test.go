package decode_test

import (
	"fmt"

	"github.com/sorotrail/sorovista/internal/decode"
)

func ExampleTruncate() {
	got := decode.Truncate("Hello, World!", 5)
	fmt.Println(got)
	// Output:
	// Hello…
}
