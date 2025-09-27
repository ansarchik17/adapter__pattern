package devices

import "fmt"

type AndroidPhone struct{}

func (a *AndroidPhone) PlugIn() {
	fmt.Println("Charging an Android phone...")
}
