package zabbix

// Inventory represents the host inventory properties in Zabbix. In HostUpdate, a nil property is
// left unchanged and new("") clears it.
type Inventory struct {
	MACAddressA *string `json:"macaddress_a,omitempty"`
	MACAddressB *string `json:"macaddress_b,omitempty"`
	// Add other inventory fields as needed, and to isEmpty
}

// isEmpty reports whether every property is nil or "".
func (i Inventory) isEmpty() bool {
	for _, p := range []*string{i.MACAddressA, i.MACAddressB} {
		if p != nil && *p != "" {
			return false
		}
	}
	return true
}
