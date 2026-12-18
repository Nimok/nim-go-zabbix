package zabbix

// Tag represents a host tag in Zabbix.
type Tag struct {
	Tag   string `json:"tag"`
	Value string `json:"value,omitempty"`
}

// InheritedTag is a tag that an item or template inherits from the host or templates it
// belongs to, returned by SelectInheritedTags (Zabbix 8.0+).
type InheritedTag struct {
	Tag      string `json:"tag"`
	Value    string `json:"value,omitempty"`
	Object   int    `json:"object"`   // where the tag is set: 0 template, 1 host
	ObjectID string `json:"objectid"` // ID of that template or host
}
