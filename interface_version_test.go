package zabbix

import (
	"context"
	"errors"
	"testing"
)

func TestHostInterfaceWriteMethodsRemoved(t *testing.T) {
	calls := map[string]func(Client) error{
		"hostinterface.create": func(c Client) error {
			_, err := c.HostInterfaceCreate(context.Background(), HostInterface{})
			return err
		},
		"hostinterface.update": func(c Client) error {
			_, err := c.HostInterfaceUpdate(context.Background(), HostInterface{})
			return err
		},
		"hostinterface.delete": func(c Client) error {
			_, err := c.HostInterfaceDelete(context.Background(), []string{"1"})
			return err
		},
	}

	for method, call := range calls {
		t.Run(method+" on 8.0", func(t *testing.T) {
			fake, url := newFakeZabbix(t, "8.0.1", "")
			client := authenticatedClient(t, url)

			err := call(client)
			if !errors.Is(err, ErrMethodRemoved) {
				t.Fatalf("error = %v, want ErrMethodRemoved", err)
			}
			if _, called := fake.header(method); called {
				t.Fatalf("%s was sent to the server, want it refused locally", method)
			}
		})

		t.Run(method+" on 7.4", func(t *testing.T) {
			fake, url := newFakeZabbix(t, "7.4.6", "")
			client := authenticatedClient(t, url)

			if err := call(client); err != nil {
				t.Fatalf("error = %v, want nil", err)
			}
			if _, called := fake.header(method); !called {
				t.Fatalf("%s was not sent to the server", method)
			}
		})
	}
}

func authenticatedClient(t *testing.T, url string) Client {
	t.Helper()
	client, err := NewClient(url, WithAPIToken("secret-token"))
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Authenticate(context.Background()); err != nil {
		t.Fatalf("Authenticate() error: %v", err)
	}
	return client
}
