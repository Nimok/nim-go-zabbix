//go:build integration

package zabbix_test

import (
	"context"
	"slices"
	"testing"

	zabbix "github.com/nimok/nim-go-zabbix"
)

func TestHostgroupGet(t *testing.T) {
	ctx := context.Background()

	client, err := zabbix.NewClient(url, zabbix.WithUserPass(user, passwd))
	if err != nil {
		t.Fatal(err)
	}

	// Authenticate
	if err := client.Authenticate(ctx); err != nil {
		t.Fatal("Initial auth failed:", err)
	}

	filter := make(map[string]any, 0)
	filter["name"] = "Zabbix servers"

	hostgroups, err := client.HostgroupGet(ctx, zabbix.HostGroupGetParameters{
		GetParameters: zabbix.GetParameters{
			Filter: filter,
			Output: "extend",
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	if len(hostgroups) == 0 {
		t.Fatal("No hostgroups found")
	}

	if hostgroups[0].Name != "Zabbix servers" {
		t.Fatal("Hostgroup name does not match")
	}

}

// TestHostgroupGetSorted checks that GetParameters.Sortfield reaches the server. It sorts
// descending, because the server returns host groups by ascending name when no sort is given.
func TestHostgroupGetSorted(t *testing.T) {
	client, err := zabbix.NewClient(url, zabbix.WithAPIToken(token))
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Authenticate(context.Background()); err != nil {
		t.Fatalf("Authenticate() error: %v", err)
	}

	// Groups every Zabbix install has.
	want := []string{"Zabbix servers", "Virtual machines", "Linux servers", "Hypervisors", "Discovered hosts"}
	groups, err := client.HostgroupGet(t.Context(), zabbix.HostGroupGetParameters{
		GetParameters: zabbix.GetParameters{
			Output:    []string{"groupid", "name"},
			Filter:    map[string]any{"name": want},
			Sortfield: []string{"name"},
			Sortorder: zabbix.GetParametersSortOrderDESC,
		},
	})
	if err != nil {
		t.Fatalf("HostgroupGet() error: %v", err)
	}
	var got []string
	for _, g := range groups {
		got = append(got, g.Name)
	}
	if !slices.Equal(got, want) {
		t.Errorf("groups sorted by name descending = %q, want %q", got, want)
	}
}
