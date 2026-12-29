package zabbix

import "slices"

// MacroType represents the type of a user macro (`type`).
type MacroType int

const (
	MacroTypeText   MacroType = 0 // Default
	MacroTypeSecret MacroType = 1 // The server never returns the value
	MacroTypeVault  MacroType = 2 // Value is a path in the vault
)

// Macro represents a user macro in Zabbix.
//
// The server never returns the value of a secret macro, so Value is nil when read. HostUpdate keeps
// the secret as long as the macro has its HostMacroID; without it, the server rejects the update.
//
// HostUpdate replaces the host's macros with the given list. A macro given with its HostMacroID is
// updated in place, and its nil fields are left unchanged. A macro given without it is created, and
// needs a Value. The server refuses to change a macro that low-level discovery created: to replace
// it with a regular one, give the new macro without HostMacroID.
type Macro struct {
	HostMacroID string     `json:"hostmacroid,omitempty"` // ID of the host macro; read-only, not sent on create
	Macro       string     `json:"macro"`                 // e.g. "{$SNMP_COMMUNITY}"
	Value       *string    `json:"value,omitempty"`       // Required to create a macro; nil when read from a secret macro
	Type        *MacroType `json:"type,omitempty"`        // e.g. MacroTypeSecret; nil leaves the server default (text) or the current type
	Description *string    `json:"description,omitempty"`
}

// macrosWithoutIDs returns macros without their HostMacroID, which the server only accepts on update.
// It lets HostCreate and HostMassAdd take the macros of a host from HostGet.
func macrosWithoutIDs(macros []Macro) []Macro {
	macros = slices.Clone(macros)
	for i := range macros {
		macros[i].HostMacroID = ""
	}
	return macros
}
