package client

import "assignment3/interfaces"

type Client struct {
}

func (c *Client) ChargeDevice(device interfaces.Charger) {
	device.Charge()
}
