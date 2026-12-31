package debugging

import (
	"os"
	"sync"
)

var IsDebugMode = sync.OnceValue(func() bool {
	return os.Getenv("TONEARM_DEBUG") == "1"
})
