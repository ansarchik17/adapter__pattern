package main

func main() {
	client := &Client{}

	apple := &ApplePhone{}
	client.ChargeDevice(apple)

	android := &AndroidPhone{}
	androidAdapter := &AndroidAdapter{android: android}
	client.ChargeDevice(androidAdapter)
}
