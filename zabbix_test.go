package zabbix_test

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/joho/godotenv"
	zabbix "github.com/nimok/nim-go-zabbix"
)

var url string
var user string
var passwd string
var token string

func TestMain(m *testing.M) {

	_ = godotenv.Load()

	// Defaults match docker/docker-compose-testing.yml (make zabbix-up).
	url = getenvOr("TESTING_ZABBIX_URL", "http://localhost:8282/api_jsonrpc.php")
	user = getenvOr("TESTING_ZABBIX_USER", "Admin")
	passwd = getenvOr("TESTING_ZABBIX_PASS", "zabbix")

	bootstrapTokenId := setup()

	code := m.Run()

	teardown(bootstrapTokenId)

	os.Exit(code)
}

func getenvOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func setup() (tokenId string) {
	fmt.Println("setting up tests")
	ctx := context.Background()

	client, err := zabbix.NewClient(url, zabbix.WithUserPass(user, passwd))
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	// Authenticate
	if err := client.Authenticate(context.Background()); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	params := zabbix.Token{
		Name:   "bootstrap-token",
		UserID: "1",
	}

	tokenResp, err := client.TokenCreate(ctx, params)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	genResp, err := client.TokenGenerate(ctx, tokenResp.TokenIDs)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	token = genResp[0].Token

	return genResp[0].TokenId
}

func teardown(bootstrapTokenId string) {
	fmt.Println("tearing down tests")
	ctx := context.Background()

	client, err := zabbix.NewClient(url, zabbix.WithUserPass(user, passwd))
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	// Authenticate
	if err := client.Authenticate(context.Background()); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	_, err = client.TokenDelete(ctx, zabbix.TokenDeleteParameters{
		bootstrapTokenId,
	})
	if err != nil {
		fmt.Println("cleanup failed, you might need to do some manual cleanup")
	}
	client.Logout(ctx)
}

// TestServerVersion checks version detection against the real server. When
// TESTING_ZABBIX_VERSION is set (e.g. "8.0", as CI does per matrix entry) it also
// checks that the tests really ran against that major.minor.
func TestServerVersion(t *testing.T) {
	client, err := zabbix.NewClient(url, zabbix.WithUserPass(user, passwd))
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Authenticate(context.Background()); err != nil {
		t.Fatalf("Authenticate() error: %v", err)
	}
	defer client.Logout(context.Background())

	v := client.ServerVersion()
	if !v.AtLeast(7, 0) {
		t.Fatalf("ServerVersion() = %v, want 7.0 or newer", v)
	}

	raw, err := client.APIInfoVersion(context.Background())
	if err != nil {
		t.Fatalf("APIInfoVersion() error: %v", err)
	}
	parsed, err := zabbix.ParseVersion(raw)
	if err != nil {
		t.Fatalf("ParseVersion(%q) error: %v", raw, err)
	}
	if parsed != v {
		t.Fatalf("APIInfoVersion() = %v, ServerVersion() = %v; want equal", parsed, v)
	}

	if want := os.Getenv("TESTING_ZABBIX_VERSION"); want != "" {
		if got := fmt.Sprintf("%d.%d", v.Major, v.Minor); got != want {
			t.Fatalf("server is Zabbix %v, want %s (TESTING_ZABBIX_VERSION)", v, want)
		}
	}
	t.Logf("running against Zabbix %v", v)
}

func TestClientWithoutAnyAuthMethod(t *testing.T) {
	_, err := zabbix.NewClient("any url")
	if err == nil {
		t.Log("client should not be allowed to be created without auth")
		t.FailNow()
	}

}

func TestClientWithUserPass(t *testing.T) {
	client, err := zabbix.NewClient(url, zabbix.WithUserPass(user, passwd),
		zabbix.WithErrorCallback(func(err error) {
			t.Error(err)
		}))
	if err != nil {
		t.Log(err)
		t.FailNow()
	}

	client.Authenticate(context.Background())
	err = client.StartTokenRefresher(3 * time.Second)
	if err != nil {
		t.Log(err)
		t.Fail()
	}
	time.Sleep(15 * time.Second)

	filter := make(map[string]any, 0)
	filter["host"] = "Zabbix server"

	hosts, err := client.HostGet(context.TODO(), zabbix.HostGetParameters{
		GetParameters: zabbix.GetParameters{
			Filter: filter,
			Output: "extend",
		},
	})
	if err != nil {
		t.Log(err)
		t.FailNow()
	}

	if len(hosts) == 0 {
		t.Log("No hosts found")
		t.FailNow()
	}
	client.StopTokenRefresher()
}

func TestClientWithAPIToken(t *testing.T) {
	client, err := zabbix.NewClient(url, zabbix.WithAPIToken(token),
		zabbix.WithErrorCallback(func(err error) {
			t.Log(err)
		}))
	if err != nil {
		t.Log(err)
		t.FailNow()
	}

	err = client.Authenticate(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	filter := make(map[string]any, 0)
	filter["host"] = "Zabbix server"

	hosts, err := client.HostGet(context.TODO(), zabbix.HostGetParameters{
		GetParameters: zabbix.GetParameters{
			Filter: filter,
			Output: "extend",
		},
	})
	if err != nil {
		t.Log(err)
		t.FailNow()
	}

	if len(hosts) == 0 {
		t.Log("No hosts found")
		t.FailNow()
	}

}
