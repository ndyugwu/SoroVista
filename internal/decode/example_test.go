package decode_test

import (
	"fmt"

	"github.com/sorotrail/sorovista/internal/decode"
)

func ExampleShorten() {
	// Shorten abbreviates a long identifier for table display,
	// keeping the specified number of runes from each end.
	id := "CDLZFC3SYJYDZT7K67VZ75HPJVIEUVNIXF47ZG2FB2RMQQVU2HHGCYSC"
	short := decode.Shorten(id, 6)
	fmt.Println(short)

	// Output:
	// CDLZFC…HGCYSC
}
