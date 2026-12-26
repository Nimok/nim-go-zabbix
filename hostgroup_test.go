package zabbix_test

import (
	"context"
	"slices"
	"testing"

	zabbix "github.com/nimok/nim-go-zabbix"
)

func TestHostgroupGetSortsBySharedField(t *testing.T) {
	client, err := zabbix.NewClient(url, zabbix.WithAPIToken(token))
	if err != nil {
		t.Fatal(err)
	}
	groups, err := client.HostgroupGet(t.Context(), zabbix.HostGroupGetParameters{
		GetParameters: zabbix.GetParameters{
			Output:    []string{"name"},
			Filter:    map[string]any{"name": []string{"Discovered hosts", "Zabbix servers"}},
			Sortfield: []string{"name"},
			Sortorder: zabbix.GetParametersSortOrderDESC,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, group := range groups {
		names = append(names, group.Name)
	}
	if want := []string{"Zabbix servers", "Discovered hosts"}; !slices.Equal(names, want) {
		t.Errorf("group names = %v, want %v", names, want)
	}
}

func TestHostgroupGet(t *testing.T) {
	ctx := context.Background()

	client, err := zabbix.NewClient(url, zabbix.WithUserPass(user, passwd))
	if err != nil {
		t.Fatal(err)
	}

	// Authenticate
	if err := client.Authenticate(); err != nil {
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
