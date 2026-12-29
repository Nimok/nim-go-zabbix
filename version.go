package zabbix

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// ErrInvalidVersion is returned when a Zabbix version string can't be parsed.
var ErrInvalidVersion = errors.New("invalid zabbix version")

// ErrMethodRemoved is returned, without calling the server, for an API method that the
// connected Zabbix version no longer has. The error message names the replacement.
var ErrMethodRemoved = errors.New("method removed in this zabbix version")

// Version is a Zabbix server version as reported by apiinfo.version.
// The API version always matches the server (frontend) version.
type Version struct {
	Major int
	Minor int
	Patch int
}

// String returns the version formatted as "major.minor.patch".
func (v Version) String() string {
	return fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch)
}

// IsZero reports whether the version is unknown, i.e. it has not been detected yet.
func (v Version) IsZero() bool {
	return v == Version{}
}

// AtLeast reports whether v is major.minor or newer. The patch level is ignored,
// since Zabbix only changes the API between minor releases.
func (v Version) AtLeast(major, minor int) bool {
	if v.Major != major {
		return v.Major > major
	}
	return v.Minor >= minor
}

// ParseVersion parses a version string such as "7.0.12" or "8.0.0rc1".
// Major and minor are required; a missing patch level is read as 0, and any
// suffix after the patch digits (e.g. "rc1", "beta2") is ignored.
func ParseVersion(s string) (Version, error) {
	parts := strings.SplitN(strings.TrimSpace(s), ".", 3)
	if len(parts) < 2 {
		return Version{}, fmt.Errorf("%w: %q", ErrInvalidVersion, s)
	}

	major, err := strconv.Atoi(parts[0])
	if err != nil || major < 0 {
		return Version{}, fmt.Errorf("%w: %q", ErrInvalidVersion, s)
	}

	minor, err := strconv.Atoi(parts[1])
	if err != nil || minor < 0 {
		return Version{}, fmt.Errorf("%w: %q", ErrInvalidVersion, s)
	}

	patch := 0
	if len(parts) == 3 {
		digits := parts[2]
		if i := strings.IndexFunc(digits, func(r rune) bool { return r < '0' || r > '9' }); i >= 0 {
			digits = digits[:i]
		}
		if digits == "" {
			return Version{}, fmt.Errorf("%w: %q", ErrInvalidVersion, s)
		}
		patch, err = strconv.Atoi(digits)
		if err != nil {
			return Version{}, fmt.Errorf("%w: %q", ErrInvalidVersion, s)
		}
	}

	return Version{Major: major, Minor: minor, Patch: patch}, nil
}

// APIInfoVersion calls apiinfo.version and returns the raw version string.
// The method is available without authentication, and Zabbix rejects it when
// credentials are sent, so it never carries the bearer token.
func (c *zabbixClient) APIInfoVersion(ctx context.Context) (string, error) {
	var result string

	err := c.doRequest(ctx, "apiinfo.version", []string{}, &result, "")
	if err != nil {
		return "", err
	}

	return result, nil
}

// ServerVersion returns the Zabbix version last detected by Authenticate, also if the login or
// token check after the detection failed. It is the zero Version before then.
func (c *zabbixClient) ServerVersion() Version {
	c.versionLock.RLock()
	defer c.versionLock.RUnlock()
	return c.version
}

func (c *zabbixClient) detectVersion(ctx context.Context) error {
	raw, err := c.APIInfoVersion(ctx)
	if err != nil {
		return fmt.Errorf("detect zabbix version: %w", err)
	}

	v, err := ParseVersion(raw)
	if err != nil {
		return fmt.Errorf("detect zabbix version: %w", err)
	}

	c.versionLock.Lock()
	c.version = v
	c.versionLock.Unlock()

	return nil
}

// removedIn returns ErrMethodRemoved if the server is Zabbix major.minor or newer, where
// method no longer exists; use says what to call instead. When the version is not known
// yet (Authenticate has not run), it returns nil and leaves the decision to the server.
func (c *zabbixClient) removedIn(method string, major, minor int, use string) error {
	v := c.ServerVersion()
	if v.IsZero() || !v.AtLeast(major, minor) {
		return nil
	}
	return fmt.Errorf("%w: %s was removed in Zabbix %d.%d (server is %s); %s", ErrMethodRemoved, method, major, minor, v, use)
}
