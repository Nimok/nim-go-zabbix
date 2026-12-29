package zabbix

import "context"

// Template is a Zabbix template. To link one to a host, add it to Host.Templates.
type Template struct {
	TemplateID    string  `json:"templateid,omitempty"`     // ID of the template; read-only, required for update operations
	Host          string  `json:"host,omitempty"`           // Technical name of the template; required for create operations
	Name          string  `json:"name,omitempty"`           // Visible name of the template; defaults to 'host' if not set
	Description   *string `json:"description,omitempty"`    // Description of the template
	UUID          string  `json:"uuid,omitempty"`           // Universal unique identifier; auto-generated if not provided
	VendorName    *string `json:"vendor_name,omitempty"`    // Template vendor name; both vendor_name and vendor_version should be set or left empty for create operations
	VendorVersion *string `json:"vendor_version,omitempty"` // Template vendor version; both vendor_name and vendor_version should be set or left empty for create operations

	// Returned by template.get when the matching Select* parameter is set
	Tags   []Tag   `json:"tags,omitzero"`   // SelectTags: the template's own tags
	Macros []Macro `json:"macros,omitzero"` // SelectMacros: the template's own macros

	// Returned by template.get when the matching Select* parameter is set (read-only)
	InheritedTags   []InheritedTag      `json:"inheritedTags,omitempty"`   // SelectInheritedTags (Zabbix 8.0+): tags from linked templates
	TemplateGroups  []TemplateGroup     `json:"templategroups,omitempty"`  // SelectTemplateGroups: the groups the template belongs to
	ParentTemplates []Template          `json:"parentTemplates,omitempty"` // SelectParentTemplates: the templates linked to this one
	ChildTemplates  []Template          `json:"templates,omitempty"`       // SelectTemplates: the templates this one is linked to
	Hosts           []Host              `json:"hosts,omitempty"`           // SelectHosts: the hosts this template is linked to
	Items           []Item              `json:"items,omitempty"`           // SelectItems
	Triggers        []Trigger           `json:"triggers,omitempty"`        // SelectTriggers
	Graphs          []Graph             `json:"graphs,omitempty"`          // SelectGraphs
	HTTPTests       []HTTPTest          `json:"httpTests,omitempty"`       // SelectHTTPTests: web scenarios
	Dashboards      []TemplateDashboard `json:"dashboards,omitempty"`      // SelectDashboards
	ValueMaps       []ValueMap          `json:"valuemaps,omitempty"`       // SelectValueMaps
	DiscoveryRules  []ItemDiscoveryRule `json:"discoveryRules,omitempty"`  // SelectDiscoveryRules (Zabbix 7.4+): the template's LLD rules
	Discoveries     []ItemDiscoveryRule `json:"discoveries,omitempty"`     // SelectDiscoveries (deprecated in 7.4): the template's LLD rules

	// Counts of related objects, filled when the select parameter named in the comment is
	// SelectCount ("count"). Read-only: never sent.
	DashboardsCount      int `json:"-" count:"dashboards"`      // SelectDashboards
	DiscoveriesCount     int `json:"-" count:"discoveries"`     // SelectDiscoveries
	DiscoveryRulesCount  int `json:"-" count:"discoveryRules"`  // SelectDiscoveryRules
	GraphsCount          int `json:"-" count:"graphs"`          // SelectGraphs
	HostsCount           int `json:"-" count:"hosts"`           // SelectHosts
	HTTPTestsCount       int `json:"-" count:"httpTests"`       // SelectHTTPTests
	ItemsCount           int `json:"-" count:"items"`           // SelectItems
	ParentTemplatesCount int `json:"-" count:"parentTemplates"` // SelectParentTemplates
	ChildTemplatesCount  int `json:"-" count:"templates"`       // SelectTemplates
	TriggersCount        int `json:"-" count:"triggers"`        // SelectTriggers
}

// TemplateGroup is a group of templates.
type TemplateGroup struct {
	GroupID string `json:"groupid,omitempty"`
	Name    string `json:"name,omitempty"`
	UUID    string `json:"uuid,omitempty"`
}

// TemplateDashboard is a dashboard of a template, without its pages.
type TemplateDashboard struct {
	DashboardID   string                      `json:"dashboardid,omitempty"`
	TemplateID    string                      `json:"templateid,omitempty"`
	Name          string                      `json:"name,omitempty"`
	DisplayPeriod int                         `json:"display_period,omitempty"` // seconds each page is shown, unless the page sets its own
	AutoStart     *TemplateDashboardAutoStart `json:"auto_start,omitempty"`     // whether the slideshow starts by itself, e.g. TemplateDashboardAutoStartEnabled (default)
	UUID          string                      `json:"uuid,omitempty"`
}

// TemplateDashboardAutoStart is whether the slideshow of a template dashboard starts by itself (`auto_start`).
type TemplateDashboardAutoStart int

const (
	TemplateDashboardAutoStartDisabled TemplateDashboardAutoStart = 0
	TemplateDashboardAutoStartEnabled  TemplateDashboardAutoStart = 1
)

// TemplateGetParams are the parameters of TemplateGet and TemplateCount.
//
// SelectTags, SelectMacros, SelectTemplateGroups, SelectValueMaps and SelectInheritedTags don't support
// SelectCount: the server returns nothing for them, or an error, depending on the select and its version.
type TemplateGetParams struct {
	GetParams

	TemplateIDs           []string     `json:"templateids,omitempty"`
	GroupIDs              []string     `json:"groupids,omitempty"`
	ParentTemplateIDs     []string     `json:"parentTemplateids,omitempty"`
	HostIDs               []string     `json:"hostids,omitempty"`
	GraphIDs              []string     `json:"graphids,omitempty"`
	ItemIDs               []string     `json:"itemids,omitempty"`
	TriggerIDs            []string     `json:"triggerids,omitempty"`
	WithItems             bool         `json:"with_items,omitempty"`
	WithTriggers          bool         `json:"with_triggers,omitempty"`
	WithGraphs            bool         `json:"with_graphs,omitempty"`
	WithHTTPTests         bool         `json:"with_httptests,omitempty"`
	EvalType              *TagEvalType `json:"evaltype,omitempty"` // TagEvalTypeAndOr (default) or TagEvalTypeOr
	Tags                  []TagFilter  `json:"tags,omitempty"`
	SelectTags            any          `json:"selectTags,omitempty"`
	SelectHosts           any          `json:"selectHosts,omitempty"`
	SelectTemplateGroups  any          `json:"selectTemplateGroups,omitempty"`
	SelectTemplates       any          `json:"selectTemplates,omitempty"` // result goes to Template.ChildTemplates
	SelectParentTemplates any          `json:"selectParentTemplates,omitempty"`
	SelectHTTPTests       any          `json:"selectHttpTests,omitempty"`
	SelectItems           any          `json:"selectItems,omitempty"`
	SelectDiscoveryRules  any          `json:"selectDiscoveryRules,omitempty"` // Zabbix 7.4+; result goes to Template.DiscoveryRules. 7.0 ignores it.
	SelectTriggers        any          `json:"selectTriggers,omitempty"`
	SelectGraphs          any          `json:"selectGraphs,omitempty"`
	SelectMacros          any          `json:"selectMacros,omitempty"`
	SelectDashboards      any          `json:"selectDashboards,omitempty"`
	SelectValueMaps       any          `json:"selectValueMaps,omitempty"`
	SelectInheritedTags   any          `json:"selectInheritedTags,omitempty"` // Zabbix 8.0+; older servers ignore it
	InheritedTags         bool         `json:"inheritedTags,omitempty"`       // Tags also match the tags of linked templates (Zabbix 8.0+; older servers ignore it)
	LimitSelects          int          `json:"limitSelects,omitempty"`

	// Result goes to Template.Discoveries.
	//
	// Deprecated: Zabbix 7.4 replaced selectDiscoveries with SelectDiscoveryRules; 8.0 still accepts it.
	SelectDiscoveries any `json:"selectDiscoveries,omitempty"`
}

func (z *zabbixClient) TemplateGet(ctx context.Context, params TemplateGetParams) ([]Template, error) {

	var result []Template

	err := z.makeRequest(ctx, "template.get", params, &result)
	if err != nil {
		return nil, err
	}

	return result, nil
}

// TemplateCount returns the number of templates TemplateGet would return for params
// (template.get with countOutput).
func (z *zabbixClient) TemplateCount(ctx context.Context, params TemplateGetParams) (int, error) {
	return z.count(ctx, "template.get", params)
}
