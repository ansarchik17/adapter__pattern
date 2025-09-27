package client

type Client struct {
}

func (c *Client) ChargeDevice(device Charger) {
	device.Charge()
}
