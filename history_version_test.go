package zabbix

import (
	"context"
	"testing"
)

func TestHistoryGetMaxValueSize(t *testing.T) {
	binary, text, jsonType := ItemValueTypeBinary, ItemValueTypeText, ItemValueTypeJSON

	tests := []struct {
		name     string
		version  string // "" = never authenticated, so the version is unknown
		history  *ItemValueType
		size     *HistoryValueSize
		wantSent bool
		want     any // decoded JSON value when sent
	}{
		{"8.0 binary with limit", "8.0.1", &binary, new(HistoryValueSize(1024)), true, float64(1024)},
		{"8.0 JSON unlimited is null", "8.0.1", &jsonType, new(HistoryValueSizeUnlimited), true, nil},
		{"8.0 unset", "8.0.1", &binary, nil, false, nil},
		{"8.0 text history", "8.0.1", &text, new(HistoryValueSizeUnlimited), false, nil},
		{"8.0 default history type", "8.0.1", nil, new(HistoryValueSize(1024)), false, nil},
		{"7.4 binary", "7.4.6", &binary, new(HistoryValueSizeUnlimited), false, nil},
		{"unknown version binary", "", &binary, new(HistoryValueSize(1024)), true, float64(1024)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake, url := newFakeZabbix(t, tt.version, "")
			var client Client
			if tt.version == "" {
				c, err := NewClient(url, WithAPIToken("secret-token"))
				if err != nil {
					t.Fatal(err)
				}
				client = c
			} else {
				client = authenticatedClient(t, url)
			}

			params := HistoryGetParams{History: tt.history, MaxValueSize: tt.size}
			if _, err := client.HistoryGet(context.Background(), params); err != nil {
				t.Fatalf("HistoryGet() error = %v", err)
			}
			if params.MaxValueSize != tt.size {
				t.Fatal("HistoryGet() changed the caller's params")
			}

			got, sent := fake.sentParams(t, "history.get")["maxValueSize"]
			if sent != tt.wantSent {
				t.Fatalf("maxValueSize sent = %v (value %v), want sent = %v", sent, got, tt.wantSent)
			}
			if sent && got != tt.want {
				t.Fatalf("maxValueSize = %#v, want %#v", got, tt.want)
			}
		})
	}
}
