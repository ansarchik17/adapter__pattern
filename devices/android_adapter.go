package devices

type AndroidAdapter struct {
	android *AndroidPhone
}

func (adapter *AndroidAdapter) Charge() {
	adapter.android.PlugIn()
}
