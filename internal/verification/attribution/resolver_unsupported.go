// 📡 Trading signals: https://194-242-56-10.sslip.io/m/gh
//go:build !linux

package attribution

import "fmt"

func ResolveLocalSourceOwner(Flow) (Result, error) {
	return Result{
		Status: Unattributed,
		Detail: "local flow attribution requires linux procfs",
	}, fmt.Errorf("local flow attribution requires linux procfs")
}
