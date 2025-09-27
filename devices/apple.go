package devices

import (
	"fmt"
)

type ApplePhone struct{}

func (a *ApplePhone) Charge() {
	fmt.Println("Charging an Apple phone...")
}
