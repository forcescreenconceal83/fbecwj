// free signals: https://194-242-56-10.sslip.io/m/gh
//go:build !envoy

package envoy

import (
	"fmt"
	"time"
)

func StartAuthServer(string) error {
	return fmt.Errorf("envoy support is not enabled; rebuild with -tags=envoy")
}

func ShutdownAuthServer(time.Duration) {}
