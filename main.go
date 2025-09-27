package main

import (
	"assignment3/client"
	"assignment3/devices"
)

func main() {
	client := &client.Client{}

	applePhone := &devices.ApplePhone{}
	client.ChargeDevice(applePhone)

	androidPhone := &devices.AndroidPhone{}
	androidAdapter := devices.NewAndroidAdapter(androidPhone)
	client.ChargeDevice(androidAdapter)
}
