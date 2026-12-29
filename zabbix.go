package zabbix

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"time"

	"errors"

	"github.com/mitchellh/mapstructure"
)

const (
	SelectExtendedOutput = "extend"
	// SelectCount as a select parameter returns the number of related objects instead of the
	// objects; it fills the result's count field, e.g. Host.InterfacesCount for SelectInterfaces.
	SelectCount = "count"
)

const (
	SortOrderASC  = "ASC"
	SortOrderDESC = "DESC"
)

// DefaultTimeout is how long a request may take, including reading the response, unless
// WithHTTPClient sets another client. A shorter deadline on the context still applies.
const DefaultTimeout = 60 * time.Second

// APIError is an error returned by the Zabbix API. Get it from a returned error with errors.As.
type APIError struct {
	Code    int    `json:"code"`    // JSON-RPC error code, e.g. -32602 for invalid params
	Message string `json:"message"` // short description, e.g. "Invalid params."
	Data    string `json:"data"`    // details, e.g. which parameter was wrong
}

func (e *APIError) Error() string {
	return fmt.Sprintf("API error: %d - %s %s", e.Code, e.Message, e.Data)
}

// ErrSessionTerminated matches, with errors.Is, the APIError the server returns when the client's
// session has ended, e.g. because it timed out or was logged out. Call Authenticate to log in again;
// the client doesn't do that by itself, unless the token refresher is running.
//
// The server also returns it for an API token of the wrong length, which Authenticate rejects.
var ErrSessionTerminated = errors.New("session terminated")

// Is makes errors.Is recognise ErrSessionTerminated. The server uses the same code for other errors,
// so the text has to match too; it is the same in every supported version and never translated.
func (e *APIError) Is(target error) bool {
	return target == ErrSessionTerminated &&
		e.Code == -32602 && e.Data == "Session terminated, re-login, please."
}

type Client interface {
	// Authenticate detects the Zabbix server version (see ServerVersion) and then logs in,
	// or with an API token, checks that token. A failed version detection fails the
	// call. The token refresher calls it again, which also picks up a server upgrade.
	//
	// With an API token, it returns the server's error if the token doesn't exist, is disabled
	// or has expired. The client keeps using the token, so calls work again once the token does.
	//
	// With a username and password, a client that still has a live session keeps it (and
	// extends it) instead of logging in again, so repeated calls don't leave sessions open
	// on the server; concurrent calls run one at a time. It logs in again only when there's no session or it has ended; if it
	// can't check the session, e.g. because of a timeout, it returns an error and keeps it.
	// Cancelling ctx during a login can leave the new session open on the server.
	Authenticate(ctx context.Context) error

	// StartTokenRefresher calls Authenticate every refreshInterval in the background, until
	// StopTokenRefresher is called. Errors, e.g. that an API token has stopped working, go to the
	// callback set with WithErrorCallback.
	//
	// It returns an error if refreshInterval isn't positive, and ErrTokenRefresherRunning if the
	// refresher is already running; to change the interval, stop it first.
	StartTokenRefresher(refreshInterval time.Duration) error

	// StopTokenRefresher stops the token refresher and cancels a refresh in progress; if that
	// refresh was logging in, the new session can stay open on the server. It does nothing if the
	// refresher isn't running, and the refresher can be started again afterwards. It doesn't
	// wait for a running error callback, so the callback may call it.
	StopTokenRefresher()

	// APIInfoVersion calls apiinfo.version and returns the raw version string.
	// The method is available without authentication, and Zabbix rejects it when
	// credentials are sent, so it never carries the bearer token.
	APIInfoVersion(ctx context.Context) (string, error)
	// ServerVersion returns the Zabbix version last detected by Authenticate, also if the login or
	// token check after the detection failed. It is the zero Version before then.
	ServerVersion() Version

	HostGet(ctx context.Context, params HostGetParams) ([]Host, error)
	// HostCount returns the number of hosts HostGet would return for params
	// (host.get with countOutput).
	HostCount(ctx context.Context, params HostGetParams) (int, error)
	// HostCreate creates the hosts in one request and returns their IDs in the order given. If the
	// server rejects one of them, it creates none. See Host for how to copy a host from HostGet.
	HostCreate(ctx context.Context, params []Host) (*HostCreateResponse, error)
	// HostUpdate changes the hosts in one request and returns their IDs in the order given. If the
	// server rejects one of them, it changes none. Fields that aren't set stay unchanged, but a list
	// that is set replaces the current one. See Host and Macro before you pass a host from HostGet back.
	//
	// It returns an error, and sends nothing, if an interface has an InterfaceID and the HostID of
	// another host.
	HostUpdate(ctx context.Context, params []Host) (*HostUpdateResponse, error)
	HostDelete(ctx context.Context, params []string) (*HostDeleteResponse, error)
	// HostMassAdd adds groups, interfaces, macros and templates to the hosts. It keeps what they
	// already have.
	HostMassAdd(ctx context.Context, params HostMassAddParams) (*HostMassAddResponse, error)

	HostInterfaceGet(ctx context.Context, params HostInterfaceGetParams) ([]HostInterface, error)
	// HostInterfaceCount returns the number of host interfaces HostInterfaceGet would return for params
	// (hostinterface.get with countOutput).
	HostInterfaceCount(ctx context.Context, params HostInterfaceGetParams) (int, error)
	// HostInterfaceCreate adds an interface to a host.
	//
	// Deprecated: Zabbix 8.0 removed hostinterface.create, so this returns ErrMethodRemoved there. Use
	// HostMassAdd with Interfaces, which works on every version.
	HostInterfaceCreate(ctx context.Context, params HostInterface) (*HostInterfaceCreateResponse, error)
	// HostInterfaceUpdate changes an interface of a host.
	//
	// Deprecated: Zabbix 8.0 removed hostinterface.update, so this returns ErrMethodRemoved there. Use
	// HostUpdate with the host's full interface list, which works on every version: interfaces given
	// with their InterfaceID are updated in place, and interfaces left out are deleted.
	HostInterfaceUpdate(ctx context.Context, params HostInterface) (*HostInterfaceUpdateResponse, error)
	// HostInterfaceDelete deletes the interfaces with the given IDs.
	//
	// Deprecated: Zabbix 8.0 removed hostinterface.delete, so this returns ErrMethodRemoved there. Use
	// HostUpdate with only the interfaces to keep, which works on every version.
	HostInterfaceDelete(ctx context.Context, params []string) (*HostInterfaceDeleteResponse, error)

	HostGroupGet(ctx context.Context, params HostGroupGetParams) ([]HostGroup, error)
	// HostGroupCount returns the number of host groups HostGroupGet would return for params
	// (hostgroup.get with countOutput).
	HostGroupCount(ctx context.Context, params HostGroupGetParams) (int, error)

	ProblemGet(ctx context.Context, params ProblemGetParams) ([]Problem, error)
	// ProblemCount returns the number of problems ProblemGet would return for params
	// (problem.get with countOutput).
	ProblemCount(ctx context.Context, params ProblemGetParams) (int, error)

	ProxyGet(ctx context.Context, params ProxyGetParams) ([]Proxy, error)
	// ProxyCount returns the number of proxies ProxyGet would return for params
	// (proxy.get with countOutput).
	ProxyCount(ctx context.Context, params ProxyGetParams) (int, error)
	// ProxyCreate creates the proxies in one request and returns their IDs in the order given. If the
	// server rejects one of them, it creates none.
	//
	// To copy a proxy from ProxyGet, clear ProxyID and change Name. Also:
	//   - Set Hosts to nil, unless the hosts should move to the copy.
	//   - Set TLSPSKIdentity and TLSPSK if the proxy uses a PSK: the server never returns them.
	//   - Fetch the proxy with SelectAPM on Zabbix 8.0+. Without it the copy has APM disabled.
	ProxyCreate(ctx context.Context, params []Proxy) (*ProxyCreateResponse, error)
	ProxyDelete(ctx context.Context, params []string) (*ProxyDeleteResponse, error)

	TemplateGet(ctx context.Context, params TemplateGetParams) ([]Template, error)
	// TemplateCount returns the number of templates TemplateGet would return for params
	// (template.get with countOutput).
	TemplateCount(ctx context.Context, params TemplateGetParams) (int, error)

	// TokenCreate creates the tokens in one request and returns their IDs in the order given. If the
	// server rejects one of them, it creates none. Get the secrets with TokenGenerate.
	TokenCreate(ctx context.Context, params []Token) (*TokenCreateResponse, error)
	// TokenGenerate generates a new secret for each of the tokens with the given IDs.
	TokenGenerate(ctx context.Context, params []string) ([]TokenGenerateResponse, error)
	// TokenDelete deletes the tokens with the given IDs.
	TokenDelete(ctx context.Context, params []string) (*TokenDeleteResponse, error)

	MaintenanceGet(ctx context.Context, params MaintenanceGetParams) ([]Maintenance, error)
	// MaintenanceCount returns the number of maintenances MaintenanceGet would return for params
	// (maintenance.get with countOutput).
	MaintenanceCount(ctx context.Context, params MaintenanceGetParams) (int, error)
	// MaintenanceCreate creates the maintenances in one request and returns their IDs in the order
	// given. If the server rejects one of them, it creates none. To copy a maintenance from
	// MaintenanceGet, clear its MaintenanceID and change its Name. The copy only has what was fetched,
	// so set SelectHostGroups, SelectHosts, SelectTags and SelectTimePeriods, and on Zabbix 8.0+
	// SelectTriggers and SelectEventNames.
	MaintenanceCreate(ctx context.Context, params []Maintenance) (*MaintenanceCreateResponse, error)
	// MaintenanceUpdate changes the maintenances in one request and returns their IDs in the order
	// given. If the server rejects one of them, it changes none. Fields that aren't set stay unchanged,
	// but a list that is set replaces the current one. See Maintenance before you pass a maintenance
	// from MaintenanceGet back.
	MaintenanceUpdate(ctx context.Context, params []Maintenance) (*MaintenanceUpdateResponse, error)
	// MaintenanceDelete deletes the maintenances with the given IDs.
	MaintenanceDelete(ctx context.Context, params []string) (*MaintenanceDeleteResponse, error)

	ItemGet(ctx context.Context, params ItemGetParams) ([]Item, error)
	// ItemCount returns the number of items ItemGet would return for params
	// (item.get with countOutput).
	ItemCount(ctx context.Context, params ItemGetParams) (int, error)
	// ItemCreate creates the items in one request and returns their IDs in the order given. If the
	// server rejects one of them, it creates none. See Item for how to copy an item from ItemGet.
	ItemCreate(ctx context.Context, params []Item) (*ItemCreateResponse, error)
	// ItemUpdate changes the items in one request and returns their IDs in the order given. If the
	// server rejects one of them, it changes none. Fields that aren't set stay unchanged, but a list
	// that is set replaces the current one. See Item before you pass an item from ItemGet back.
	ItemUpdate(ctx context.Context, params []Item) (*ItemUpdateResponse, error)
	// ItemDelete deletes the items with the given IDs.
	ItemDelete(ctx context.Context, params []string) (*ItemDeleteResponse, error)

	HistoryGet(ctx context.Context, params HistoryGetParams) ([]History, error)
	// HistoryCount returns the number of history values HistoryGet would return for params
	// (history.get with countOutput).
	HistoryCount(ctx context.Context, params HistoryGetParams) (int, error)
	// HistoryClear deletes the history of the items with the given IDs.
	HistoryClear(ctx context.Context, params []string) (*HistoryClearResponse, error)
	// HistoryPush sends values to items; see HistoryPushValue for which items take them. If the server
	// rejects a value, it still accepts the others and there is no error: check Error of every entry in Data.
	HistoryPush(ctx context.Context, params []HistoryPushValue) (*HistoryPushResponse, error)

	TrendGet(ctx context.Context, params TrendGetParams) ([]Trend, error)
	// TrendCount returns the number of trends TrendGet would return for params
	// (trend.get with countOutput).
	TrendCount(ctx context.Context, params TrendGetParams) (int, error)

	// Logout ends the client's session on the server. A running token refresher logs in again at
	// its next tick, so stop it first. With an API token there is no session to end: Logout
	// returns nil without calling the server, and the client can still be used.
	//
	// It returns an error that matches ErrSessionTerminated if the session has already ended. If the
	// user's role doesn't allow user.logout, it returns an error and the session stays open.
	Logout(ctx context.Context) error
}

var _ Client = (*zabbixClient)(nil)

type zabbixClient struct {
	url      string
	username string
	password string
	apiToken string

	bearerToken     string
	bearerTokenLock sync.RWMutex

	authenticating chan struct{} // holds a value while Authenticate runs

	version     Version
	versionLock sync.RWMutex

	stopRefresher context.CancelFunc // nil when the token refresher isn't running
	refresherLock sync.Mutex

	httpClient    *http.Client
	errorCallback func(error)
}

type ClientOption func(*zabbixClient)

func WithUserPass(username, password string) ClientOption {
	return func(c *zabbixClient) {
		c.username = username
		c.password = password
	}
}

// WithAPIToken makes the client use an API token. Whitespace around it is ignored, e.g. the newline
// at the end of a file it was read from.
func WithAPIToken(apiToken string) ClientOption {
	return func(c *zabbixClient) {
		c.apiToken = strings.TrimSpace(apiToken)
	}
}

// WithErrorCallback sets the function that receives errors from the token refresher. It runs on the
// refresher's goroutine. StopTokenRefresher doesn't wait for it, so after a restart two calls can
// overlap: protect shared state with a lock.
func WithErrorCallback(callback func(error)) ClientOption {
	return func(c *zabbixClient) {
		c.errorCallback = callback
	}
}

// WithHTTPClient sets the HTTP client used for all requests, e.g. for a proxy, custom TLS settings
// or a timeout other than DefaultTimeout. Its own Timeout applies; 0 means no timeout.
func WithHTTPClient(httpClient *http.Client) ClientOption {
	return func(c *zabbixClient) {
		c.httpClient = httpClient
	}
}

func NewClient(url string, opts ...ClientOption) (Client, error) {
	client := &zabbixClient{
		url:            url,
		authenticating: make(chan struct{}, 1),
		httpClient:     &http.Client{Timeout: DefaultTimeout},
		errorCallback:  func(err error) {},
	}
	for _, opt := range opts {
		opt(client)
	}

	err := validateClient(client)
	if err != nil {
		return nil, err
	}

	return client, nil
}

func validateClient(c *zabbixClient) error {
	if c.url == "" {
		return errors.New("url can't be empty")
	}

	if c.httpClient == nil {
		return errors.New("the http client can't be nil")
	}

	if c.errorCallback == nil {
		return errors.New("the error callback can't be nil")
	}

	if c.apiToken == "" {
		if c.username == "" || c.password == "" {
			return errors.New("you need to supply an api token or a user/password login")
		}
	}

	if c.apiToken != "" {
		if c.username != "" || c.password != "" {
			return errors.New("you can't supply both an api token and a user/password login")
		}
	}

	return nil
}

type apiResponse struct {
	JSONRPC string    `json:"jsonrpc"`
	Result  any       `json:"result"`
	ID      int       `json:"id"`
	Error   *APIError `json:"error,omitempty"`
}

func (c *zabbixClient) makeRequest(ctx context.Context, method string, params any, result any) error {
	c.bearerTokenLock.RLock()
	token := c.bearerToken
	c.bearerTokenLock.RUnlock()

	return c.doRequest(ctx, method, params, result, token)
}

// doRequest performs a JSON-RPC call. An empty token sends no Authorization header,
// which methods such as apiinfo.version require.
func (c *zabbixClient) doRequest(ctx context.Context, method string, params any, result any, token string) error {
	res := &apiResponse{
		Result: result,
	}

	request := map[string]any{
		"jsonrpc": "2.0",
		"method":  method,
		"params":  params,
		"id":      1,
	}

	reqBody, err := json.Marshal(request)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url, bytes.NewBuffer(reqBody))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json-rpc")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("request failed with status code: %d", resp.StatusCode)
	}

	rawConf := make(map[string]any)

	decoder := json.NewDecoder(resp.Body)
	if err := decoder.Decode(&rawConf); err != nil {
		return fmt.Errorf("json decode error: %w", err)
	}

	mapper, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{
		WeaklyTypedInput: true,
		DecodeHook:       emptyArrayToObjectHook,
		Result:           res,
		TagName:          "json",
	})
	if err != nil {
		return fmt.Errorf("mapstructure create decoder error: %v", err)
	}

	counts := takeCounts(rawConf["result"], result)
	if err := mapper.Decode(rawConf); err != nil {
		return fmt.Errorf("mapstructure decode error: %v", err)
	}
	setCounts(result, counts)

	if res.Error != nil {
		return res.Error
	}

	return nil

}

// emptyArrayToObjectHook handles Zabbix returning [] instead of an object for empty
// object properties (e.g. item valuemap, interface details). Pointer targets are left nil,
// struct and map targets get their zero value.
func emptyArrayToObjectHook(from reflect.Value, to reflect.Value) (any, error) {
	if from.Kind() != reflect.Slice || from.Len() != 0 {
		return from.Interface(), nil
	}

	switch to.Kind() {
	case reflect.Pointer:
		if to.Type().Elem().Kind() == reflect.Struct {
			return nil, nil
		}
	case reflect.Struct, reflect.Map:
		return map[string]any{}, nil
	}

	return from.Interface(), nil
}

// takeCounts handles select parameters set to SelectCount. For those the server returns the
// number of related objects as a string, e.g. "interfaces": "1", under the key the list would
// use. For each result field tagged count:"<key>", it removes such a count from the raw result
// objects, so the list field under that key doesn't fail to decode, and returns the counts by
// object index and field index for setCounts. result is what makeRequest decodes into.
func takeCounts(raw any, result any) []map[int]int {
	fields := countFields(reflect.TypeOf(result))
	objects, ok := raw.([]any)
	if len(fields) == 0 || !ok {
		return nil
	}
	counts := make([]map[int]int, len(objects))
	for i, object := range objects {
		m, ok := object.(map[string]any)
		if !ok {
			continue
		}
		for key, field := range fields {
			s, ok := m[key].(string)
			if !ok {
				continue
			}
			n, err := strconv.Atoi(s)
			if err != nil {
				continue
			}
			if counts[i] == nil {
				counts[i] = map[int]int{}
			}
			counts[i][field] = n
			delete(m, key)
		}
	}
	return counts
}

// setCounts stores the counts takeCounts took into the decoded result's count fields.
func setCounts(result any, counts []map[int]int) {
	if counts == nil {
		return
	}
	list := reflect.ValueOf(result).Elem()
	for i := 0; i < len(counts) && i < list.Len(); i++ {
		for field, n := range counts[i] {
			list.Index(i).Field(field).SetInt(int64(n))
		}
	}
}

// countFields maps the count:"<key>" tags of the element type of *[]T to their field indexes.
// Count fields are tagged json:"-", so they're never sent and the decoder leaves them alone.
func countFields(t reflect.Type) map[string]int {
	if t == nil || t.Kind() != reflect.Pointer || t.Elem().Kind() != reflect.Slice || t.Elem().Elem().Kind() != reflect.Struct {
		return nil
	}
	elem := t.Elem().Elem()
	var fields map[string]int
	for i := 0; i < elem.NumField(); i++ {
		if key := elem.Field(i).Tag.Get("count"); key != "" {
			if fields == nil {
				fields = map[string]int{}
			}
			fields[key] = i
		}
	}
	return fields
}
