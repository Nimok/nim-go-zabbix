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

// TagFilter is a tag filter of a get method.
type TagFilter struct {
	Tag      string             `json:"tag"`                // tag name (exact match)
	Value    string             `json:"value,omitempty"`    // tag value, compared using Operator
	Operator *TagFilterOperator `json:"operator,omitempty"` // e.g. TagFilterOperatorEquals; nil means the server default (Contains)
}

// TagEvalType is how the tag filters of a get method combine (`evaltype`). With either type, several
// NotEquals or NotContains filters on the same tag name must all match.
type TagEvalType int

const (
	TagEvalTypeAndOr TagEvalType = 0 // filters on the same tag name: any; on different names: all
	TagEvalTypeOr    TagEvalType = 2 // any filter
)

// TagFilterOperator compares a tag with a tag filter of a get method (`operator`).
type TagFilterOperator int

const (
	TagFilterOperatorContains    TagFilterOperator = 0
	TagFilterOperatorEquals      TagFilterOperator = 1
	TagFilterOperatorNotContains TagFilterOperator = 2
	TagFilterOperatorNotEquals   TagFilterOperator = 3
	TagFilterOperatorExists      TagFilterOperator = 4 // ignores the value
	TagFilterOperatorNotExists   TagFilterOperator = 5 // ignores the value
)
