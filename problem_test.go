//go:build integration

package zabbix_test

import (
	"context"
	"testing"
	"time"

	zabbix "github.com/nimok/nim-go-zabbix"
)

func TestGetProblems(t *testing.T) {

	ctx := context.Background()

	client, err := zabbix.NewClient(url, zabbix.WithUserPass(user, passwd))
	if err != nil {
		t.Log(err)
		t.FailNow()
	}

	// Authenticate
	if err := client.Authenticate(context.Background()); err != nil {
		t.Log("Initial auth failed:", err)
		t.FailNow()
	}
	recent := false
	_, err = client.ProblemGet(ctx, zabbix.ProblemGetParams{
		GetParams: zabbix.GetParams{
			Output:    "extend",
			Limit:     10,
			SortField: []string{"eventid"},
			SortOrder: "DESC",
		},
		Recent: &recent,
		HostIDs: []string{
			"10084",
		},
	})

	if err != nil {
		t.Log("Problem get failed:", err)
		t.FailNow()
	}
}

// TestProblemFilters creates a problem and updates it, then checks that ProblemGet returns its typed
// fields and that the filters find it, or don't.
func TestProblemFilters(t *testing.T) {
	ctx := context.Background()
	client, err := zabbix.NewClient(url, zabbix.WithUserPass(user, passwd))
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Authenticate(ctx); err != nil {
		t.Fatalf("Authenticate() error: %v", err)
	}
	defer client.Logout(ctx)
	api := newRawAPI(t)

	name := "test-problem-filters-" + time.Now().Format("20060102150405.000000")
	hostResp, err := client.HostCreate(ctx, []zabbix.Host{{Host: name, Groups: []zabbix.HostGroup{{GroupID: "2"}}}})
	if err != nil {
		t.Fatalf("HostCreate() error: %v", err)
	}
	hostID := hostResp.HostIDs[0]
	defer client.HostDelete(ctx, hostResp.HostIDs)
	itemResp, err := client.ItemCreate(ctx, []zabbix.Item{{
		HostID: hostID, Name: "value", Key: "value",
		Type: new(zabbix.ItemTypeTrapper), ValueType: new(zabbix.ItemValueTypeUnsigned),
	}})
	if err != nil {
		t.Fatalf("ItemCreate() error: %v", err)
	}
	var trigger struct {
		TriggerIDs []string `json:"triggerids"`
	}
	api.call(t, "trigger.create", map[string]any{
		"description": name, "expression": "last(/" + name + "/value)>0", "priority": zabbix.SeverityAverage,
		"tags": []map[string]string{{"tag": "service", "value": "database"}},
	}, &trigger)

	// The server may take the value before it has loaded the trigger, so push until there is a problem.
	params := zabbix.ProblemGetParams{HostIDs: []string{hostID}, SelectAcknowledges: zabbix.SelectExtendedOutput}
	var problems []zabbix.Problem
	for deadline := time.Now().Add(90 * time.Second); len(problems) == 0; {
		if time.Now().After(deadline) {
			t.Fatal("no problem after 90s")
		}
		pushTestHistory(t, ctx, client, []zabbix.HistoryPushValue{{ItemID: itemResp.ItemIDs[0], Value: "1"}})
		time.Sleep(time.Second)
		if problems, err = client.ProblemGet(ctx, params); err != nil {
			t.Fatalf("ProblemGet() error: %v", err)
		}
	}
	p := problems[0]
	if p.Source != zabbix.EventSourceTrigger || p.Object != zabbix.EventObjectTrigger || p.ObjectID != trigger.TriggerIDs[0] ||
		p.Severity != zabbix.SeverityAverage || p.Acknowledged || p.Suppressed {
		t.Errorf("new problem = %+v", p)
	}
	// Generous, because the clock of the server can differ from the one here.
	if age := time.Since(time.Unix(p.Clock, int64(p.Ns))).Abs(); age > time.Hour || p.RClock != 0 {
		t.Errorf("new problem has clock %d.%d and r_clock %d, want about now and 0", p.Clock, p.Ns, p.RClock)
	}

	action := zabbix.EventUpdateAcknowledge | zabbix.EventUpdateSeverity
	api.call(t, "event.acknowledge", map[string]any{"eventids": p.EventID, "action": action, "severity": zabbix.SeverityHigh}, nil)
	if problems, err = client.ProblemGet(ctx, params); err != nil || len(problems) != 1 {
		t.Fatalf("ProblemGet() after the update = %+v, %v; want 1 problem", problems, err)
	}
	p = problems[0]
	if p.Severity != zabbix.SeverityHigh || !p.Acknowledged || len(p.Acknowledges) != 1 {
		t.Fatalf("updated problem = %+v", p)
	}
	if a := p.Acknowledges[0]; a.Action != action || a.OldSeverity != zabbix.SeverityAverage || a.NewSeverity != zabbix.SeverityHigh || a.Clock < p.Clock {
		t.Errorf("update = %+v, want action %d from severity %d to %d", a, action, zabbix.SeverityAverage, zabbix.SeverityHigh)
	}

	api.call(t, "event.acknowledge", map[string]any{"eventids": p.EventID, "action": zabbix.EventUpdateMessage, "message": "checking"}, nil)
	counted, err := client.ProblemGet(ctx, zabbix.ProblemGetParams{HostIDs: []string{hostID}, SelectAcknowledges: zabbix.SelectCount})
	if err != nil || len(counted) != 1 || counted[0].AcknowledgesCount != 2 {
		t.Errorf("ProblemGet() with SelectCount = %+v, %v; want 1 problem with 2 updates", counted, err)
	}

	tag := func(op zabbix.TagFilterOperator, value string) []zabbix.TagFilter {
		return []zabbix.TagFilter{{Tag: "service", Operator: &op, Value: value}}
	}
	bothNot := append(tag(zabbix.TagFilterOperatorNotEquals, "database"), tag(zabbix.TagFilterOperatorNotEquals, "web")...)
	twoTags := append(tag(zabbix.TagFilterOperatorEquals, "database"), zabbix.TagFilter{Tag: "other", Operator: new(zabbix.TagFilterOperatorExists)})
	for _, tt := range []struct {
		name   string
		params zabbix.ProblemGetParams
		want   int
	}{
		{"source and object", zabbix.ProblemGetParams{Source: new(zabbix.EventSourceTrigger), Object: new(zabbix.EventObjectTrigger)}, 1},
		{"other source", zabbix.ProblemGetParams{Source: new(zabbix.EventSourceInternal), Object: new(zabbix.EventObjectItem)}, 0},
		{"severity", zabbix.ProblemGetParams{Severities: []zabbix.Severity{zabbix.SeverityHigh}}, 1},
		{"other severity", zabbix.ProblemGetParams{Severities: []zabbix.Severity{zabbix.SeverityNotClassified, zabbix.SeverityAverage}}, 0},
		{"action", zabbix.ProblemGetParams{Action: zabbix.EventUpdateAcknowledge}, 1},
		{"actions of one update", zabbix.ProblemGetParams{Action: zabbix.EventUpdateAcknowledge | zabbix.EventUpdateSeverity}, 1},
		{"actions of two updates", zabbix.ProblemGetParams{Action: zabbix.EventUpdateAcknowledge | zabbix.EventUpdateMessage}, 0},
		{"other action", zabbix.ProblemGetParams{Action: zabbix.EventUpdateSuppress}, 0},
		{"tag contains", zabbix.ProblemGetParams{Tags: tag(zabbix.TagFilterOperatorContains, "data")}, 1},
		{"tag equals", zabbix.ProblemGetParams{Tags: tag(zabbix.TagFilterOperatorEquals, "data")}, 0},
		{"tag not contains", zabbix.ProblemGetParams{Tags: tag(zabbix.TagFilterOperatorNotContains, "data")}, 0},
		{"tag not equals", zabbix.ProblemGetParams{Tags: tag(zabbix.TagFilterOperatorNotEquals, "data")}, 1},
		{"tag exists", zabbix.ProblemGetParams{Tags: tag(zabbix.TagFilterOperatorExists, "")}, 1},
		{"tag not exists", zabbix.ProblemGetParams{Tags: tag(zabbix.TagFilterOperatorNotExists, "")}, 0},
		{"all of the negative filters on a tag", zabbix.ProblemGetParams{EvalType: new(zabbix.TagEvalTypeOr), Tags: bothNot}, 0},
		{"all tags", zabbix.ProblemGetParams{EvalType: new(zabbix.TagEvalTypeAndOr), Tags: twoTags}, 0},
		{"any tag", zabbix.ProblemGetParams{EvalType: new(zabbix.TagEvalTypeOr), Tags: twoTags}, 1},
	} {
		tt.params.HostIDs = []string{hostID}
		n, err := client.ProblemCount(ctx, tt.params)
		if err != nil {
			t.Errorf("%s: ProblemCount() error: %v", tt.name, err)
		} else if n != tt.want {
			t.Errorf("%s: %d problems, want %d", tt.name, n, tt.want)
		}
	}
}
