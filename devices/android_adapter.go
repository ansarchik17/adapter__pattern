package devices

import "assignment3/interfaces"

type AndroidAdapter struct {
	android *AndroidPhone
}

func (adapter *AndroidAdapter) Charge() {
	adapter.android.PlugIn()
}

func NewAndroidAdapter(android *AndroidPhone) interfaces.Charger {
	return &AndroidAdapter{android: android}
}
