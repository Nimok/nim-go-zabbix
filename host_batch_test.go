//go:build integration

package zabbix_test

import (
	"slices"
	"testing"
	"time"

	zabbix "github.com/nimok/nim-go-zabbix"
)

// TestHostBatch creates and updates several hosts in one call. The server handles a call as a whole:
// when it rejects one host, the others stay as they were.
func TestHostBatch(t *testing.T) {
	client, api := newClearClient(t)
	ctx := t.Context()
	prefix := "test-batch-" + time.Now().Format("20060102150405.000000")
	groups := []zabbix.HostGroup{{GroupID: "2"}}

	created, err := client.HostCreate(ctx, []zabbix.Host{
		{Host: prefix + "-a", Groups: groups}, {Host: prefix + "-b", Groups: groups},
	})
	if err != nil {
		t.Fatalf("HostCreate() error: %v", err)
	}
	t.Cleanup(func() { api.call(t, "host.delete", created.HostIDs, nil) })
	if len(created.HostIDs) != 2 {
		t.Fatalf("HostCreate() returned IDs %v, want 2", created.HostIDs)
	}
	a, b := created.HostIDs[0], created.HostIDs[1]

	// check compares the name and description of every host whose technical name starts with prefix.
	check := func(when string, want map[string][2]string) {
		t.Helper()
		hosts, err := client.HostGet(ctx, zabbix.HostGetParameters{GetParams: zabbix.GetParams{
			Output: []string{"hostid", "host", "description"}, Search: map[string]string{"host": prefix}}})
		if err != nil {
			t.Fatalf("HostGet() error: %v", err)
		}
		if len(hosts) != len(want) {
			t.Errorf("%s: %d hosts, want %d", when, len(hosts), len(want))
		}
		for _, h := range hosts {
			if got := [2]string{h.Host, *h.Description}; got != want[h.HostID] {
				t.Errorf("%s: host %s has name and description %q, want %q", when, h.HostID, got, want[h.HostID])
			}
		}
	}
	check("after HostCreate", map[string][2]string{a: {prefix + "-a", ""}, b: {prefix + "-b", ""}})

	updated, err := client.HostUpdate(ctx, []zabbix.Host{
		{HostID: b, Description: new("second")}, {HostID: a, Description: new("first")},
	})
	if err != nil {
		t.Fatalf("HostUpdate() error: %v", err)
	}
	if want := []string{b, a}; !slices.Equal(updated.HostIDs, want) {
		t.Errorf("HostUpdate() returned IDs %v, want %v, the order given", updated.HostIDs, want)
	}
	want := map[string][2]string{a: {prefix + "-a", "first"}, b: {prefix + "-b", "second"}}
	check("after HostUpdate", want)

	if _, err := client.HostCreate(ctx, []zabbix.Host{{Host: prefix + "-c", Groups: groups}, {Host: prefix + "-d"}}); err == nil {
		t.Error("HostCreate() with a host without groups: no error, want the server's")
	}
	check("after a rejected HostCreate", want)
	if _, err := client.HostUpdate(ctx, []zabbix.Host{
		{HostID: a, Description: new("changed")}, {HostID: "999999999", Description: new("changed")},
	}); err == nil {
		t.Error("HostUpdate() with an unknown host: no error, want the server's")
	}
	check("after a rejected HostUpdate", want)
}
