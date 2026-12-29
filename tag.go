package zabbix

// Tag is a tag of a host, item, template or problem.
type Tag struct {
	Tag   string `json:"tag"`
	Value string `json:"value,omitempty"`
}

// InheritedTag is a tag that an item or template inherits from the host or templates it
// belongs to, returned by SelectInheritedTags (Zabbix 8.0+).
type InheritedTag struct {
	Tag      string             `json:"tag"`
	Value    string             `json:"value,omitempty"`
	Object   InheritedTagObject `json:"object"`   // where the tag is set: InheritedTagObjectTemplate or InheritedTagObjectHost
	ObjectID string             `json:"objectid"` // ID of that template or host
}

// InheritedTagObject is the type of object an inherited tag is set on (`object`, Zabbix 8.0+).
type InheritedTagObject int

const (
	InheritedTagObjectTemplate InheritedTagObject = 0
	InheritedTagObjectHost     InheritedTagObject = 1
)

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
