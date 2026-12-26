package zabbix

import (
	"context"
	"encoding/json"
)

// Template represents a template to be linked to a host in Zabbix.
type Template struct {
	TemplateID    string `json:"templateid,omitempty"`     // ID of the template; read-only, required for update operations
	Host          string `json:"host,omitempty"`           // Technical name of the template; required for create operations
	Name          string `json:"name,omitempty"`           // Visible name of the template; defaults to 'host' if not set
	Description   string `json:"description,omitempty"`    // Description of the template
	UUID          string `json:"uuid,omitempty"`           // Universal unique identifier; auto-generated if not provided
	VendorName    string `json:"vendor_name,omitempty"`    // Template vendor name; both vendor_name and vendor_version should be set or left empty for create operations
	VendorVersion string `json:"vendor_version,omitempty"` // Template vendor version; both vendor_name and vendor_version should be set or left empty for create operations

	InheritedTags []InheritedTag `json:"inheritedTags,omitempty"` // Tags from linked templates; returned by SelectInheritedTags (Zabbix 8.0+)

	// Returned by template.get when the matching Select* parameter is set (read-only)
	DiscoveryRules []ItemDiscoveryRule `json:"discoveryRules,omitempty"` // SelectDiscoveryRules (Zabbix 7.4+): the template's LLD rules
	Discoveries    []ItemDiscoveryRule `json:"discoveries,omitempty"`    // SelectDiscoveries (deprecated in 7.4): the template's LLD rules

	// Counts of related objects, filled when the select parameter named in the comment is
	// SelectCount ("count"). Read-only: never sent.
	DashboardsCount      int `json:"-" count:"dashboards"`      // SelectDashboards
	DiscoveriesCount     int `json:"-" count:"discoveries"`     // SelectDiscoveries
	DiscoveryRulesCount  int `json:"-" count:"discoveryRules"`  // SelectDiscoveryRules
	GraphsCount          int `json:"-" count:"graphs"`          // SelectGraphs
	HostsCount           int `json:"-" count:"hosts"`           // SelectHosts
	HttpTestsCount       int `json:"-" count:"httpTests"`       // SelectHttpTests
	ItemsCount           int `json:"-" count:"items"`           // SelectItems
	ParentTemplatesCount int `json:"-" count:"parentTemplates"` // SelectParentTemplates
	TemplatesCount       int `json:"-" count:"templates"`       // SelectTemplates
	TriggersCount        int `json:"-" count:"triggers"`        // SelectTriggers
}

type TemplateGetParameters struct {
	GetParameters

	TemplateIDs           []string            `json:"templateids,omitempty"`
	GroupIDs              []string            `json:"groupids,omitempty"`
	ParentTemplateIDs     []string            `json:"parentTemplateids,omitempty"`
	HostIDs               []string            `json:"hostids,omitempty"`
	GraphIDs              []string            `json:"graphids,omitempty"`
	ItemIDs               []string            `json:"itemids,omitempty"`
	TriggerIDs            []string            `json:"triggerids,omitempty"`
	WithItems             bool                `json:"with_items,omitempty"`
	WithTriggers          bool                `json:"with_triggers,omitempty"`
	WithGraphs            bool                `json:"with_graphs,omitempty"`
	WithHTTPTests         bool                `json:"with_httptests,omitempty"`
	EvalType              int                 `json:"evaltype,omitempty"`
	Tags                  []map[string]string `json:"tags,omitempty"`
	SelectTags            any                 `json:"selectTags,omitempty"`
	SelectHosts           any                 `json:"selectHosts,omitempty"`
	SelectTemplateGroups  any                 `json:"selectTemplateGroups,omitempty"`
	SelectTemplates       any                 `json:"selectTemplates,omitempty"`
	SelectParentTemplates any                 `json:"selectParentTemplates,omitempty"`
	SelectHttpTests       any                 `json:"selectHttpTests,omitempty"`
	SelectItems           any                 `json:"selectItems,omitempty"`
	SelectDiscoveryRules  any                 `json:"selectDiscoveryRules,omitempty"` // Zabbix 7.4+; result goes to Template.DiscoveryRules. 7.0 ignores it.
	SelectTriggers        any                 `json:"selectTriggers,omitempty"`
	SelectGraphs          any                 `json:"selectGraphs,omitempty"`
	SelectMacros          any                 `json:"selectMacros,omitempty"`
	SelectDashboards      any                 `json:"selectDashboards,omitempty"`
	SelectValueMaps       any                 `json:"selectValueMaps,omitempty"`
	SelectInheritedTags   any                 `json:"selectInheritedTags,omitempty"` // Zabbix 8.0+; older servers ignore it
	InheritedTags         bool                `json:"inheritedTags,omitempty"`       // Tags also match the tags of linked templates (Zabbix 8.0+; older servers ignore it)
	LimitSelects          int                 `json:"limitSelects,omitempty"`
	SortField             any                 `json:"sortfield,omitempty"`

	// Result goes to Template.Discoveries.
	//
	// Deprecated: Zabbix 7.4 replaced selectDiscoveries with SelectDiscoveryRules; 8.0 still accepts it.
	SelectDiscoveries any `json:"selectDiscoveries,omitempty"`
}

// MarshalJSON uses the shared parameters when the template overrides are unset.
func (p TemplateGetParameters) MarshalJSON() ([]byte, error) {
	type params TemplateGetParameters
	if p.SortField == nil && len(p.Sortfield) > 0 {
		p.SortField = p.Sortfield
	}
	if p.SelectHosts == nil {
		p.SelectHosts = p.GetParameters.SelectHosts
	}
	if p.SelectItems == nil {
		p.SelectItems = p.GetParameters.SelectItems
	}
	if p.SelectTriggers == nil {
		p.SelectTriggers = p.GetParameters.SelectTriggers
	}
	return json.Marshal(params(p))
}

func (z *zabbixClient) TemplateGet(ctx context.Context, params TemplateGetParameters) ([]Template, error) {

	var result []Template

	err := z.makeRequest(ctx, "template.get", params, &result)
	if err != nil {
		return nil, err
	}

	return result, nil
}

// TemplateCount returns the number of templates TemplateGet would return for params
// (template.get with countOutput).
func (z *zabbixClient) TemplateCount(ctx context.Context, params TemplateGetParameters) (int, error) {
	return z.count(ctx, "template.get", params)
}
