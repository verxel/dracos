package notify

import (
	"context"
	"errors"
	"sort"
	"strconv"
	"strings"
)

// Channel is an adapter for a notification channel. Implementations must be
// **stateless** because one instance is reused concurrently across channel
// configurations. Credentials are always passed through cfg.
type Channel interface {
	// Kind returns the channel type identifier, which must match a registry key.
	Kind() string
	// Validate checks required fields and formats when saving a configuration. Its
	// errors are shown to the user, so they should identify the missing field rather
	// than just say that the configuration is invalid.
	Validate(cfg map[string]any) error
	// Send delivers a message and returns the **number of items actually delivered**
	// along with any error.
	//
	// The count is necessary because every platform has a message length limit, so a
	// digest may not fit all items. If the caller marks the whole batch as delivered,
	// truncated items disappear from the message while the delivery history reports
	// success. The caller marks only the first kept items as delivered and leaves the
	// rest for the next batch.
	//
	// An error indicates delivery failure. A *PermanentError indicates that the
	// failure should not be retried. Ignore kept when an error is returned.
	Send(ctx context.Context, cfg map[string]any, m Message) (int, error)
	// DefaultRatePerMin returns the channel's recommended maximum deliveries per
	// minute. It is used as the default rate limit for new channel instances. A return
	// value of 0 means there is no known limit.
	DefaultRatePerMin() int
	// SecretKeys returns the names of credential fields in the channel configuration.
	// Their values are masked in API responses, and masked values preserve the stored
	// values during updates. Only the implementation knows which fields are secrets
	// (for example, the entire Work WeChat webhook URL is a credential, while only the
	// secret field is a credential for DingTalk), so the channel must provide this
	// information rather than having callers guess.
	SecretKeys() []string
	// DestinationKeys returns the names of configuration fields that determine where
	// messages are sent.
	//
	// Like SecretKeys, this is security-sensitive. Destinations and credentials are
	// separate fields. If a user can change only the destination while keeping the
	// existing credentials, they could send stored credentials to a server they
	// control, defeating the configuration masking. See PrepareConfigUpdate.
	DestinationKeys() []string
}

// registry lists the channel implementations. It uses an explicit literal rather
// than init-time self-registration so all supported channels are visible in one
// place and missing registrations are easier to catch.
var registry = map[string]Channel{
	KindDingTalk: dingTalkChannel{},
	KindFeishu:   feishuChannel{},
	KindWeCom:    weComChannel{},
	KindWebhook:  webhookChannel{},
	KindTelegram: telegramChannel{},
	KindEmail:    emailChannel{},
}

// Get returns a channel implementation by type.
func Get(kind string) (Channel, bool) {
	c, ok := registry[kind]
	return c, ok
}

// ValidKind reports whether kind is a supported channel type.
func ValidKind(kind string) bool {
	_, ok := registry[kind]
	return ok
}

// Kinds returns all supported channel types in sorted order for stable UI display.
func Kinds() []string {
	out := make([]string, 0, len(registry))
	for k := range registry {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// PermanentError marks a delivery failure that should not be retried, such as an
// invalid credential, a rejected destination, or an invalid request body. Retries
// help only with transient failures (network issues, rate limits, or remote 5xx
// responses). Retrying a permanent failure cannot succeed and obscures the real
// error in retry logs.
type PermanentError struct{ Err error }

func (e *PermanentError) Error() string { return e.Err.Error() }
func (e *PermanentError) Unwrap() error { return e.Err }

// Permanent marks err as a permanent failure. It returns nil for a nil error, so it
// can be used as `return Permanent(someCheck())`.
func Permanent(err error) error {
	if err == nil {
		return nil
	}
	return &PermanentError{Err: err}
}

// IsPermanent reports whether the error chain contains a permanent failure marker.
func IsPermanent(err error) bool {
	var pe *PermanentError
	return errors.As(err, &pe)
}

// ---- Configuration reading helpers ----
//
// Channel configuration comes from a database JSONB column and is decoded by
// encoding/json into map[string]any. Numbers become float64 and arrays become
// []any. These helpers normalize those values and tolerate type variations from UI
// input, such as a port entered as a string.

// cfgString reads a string configuration value and trims surrounding whitespace,
// which is often introduced when copying from a web form.
func cfgString(cfg map[string]any, key string) string {
	v, ok := cfg[key]
	if !ok {
		return ""
	}
	s, ok := v.(string)
	if !ok {
		return ""
	}
	return strings.TrimSpace(s)
}

// cfgInt reads an integer configuration value from either float64 (JSON's default)
// or a string.
func cfgInt(cfg map[string]any, key string) int {
	switch v := cfg[key].(type) {
	case float64:
		return int(v)
	case int:
		return v
	case string:
		n, err := strconv.Atoi(strings.TrimSpace(v))
		if err != nil {
			return 0
		}
		return n
	default:
		return 0
	}
}

// cfgBool reads a boolean configuration value and accepts the strings "true" and
// "1" as well.
func cfgBool(cfg map[string]any, key string) bool {
	switch v := cfg[key].(type) {
	case bool:
		return v
	case string:
		s := strings.ToLower(strings.TrimSpace(v))
		return s == "true" || s == "1" || s == "yes"
	default:
		return false
	}
}

// cfgStrings reads a string array, trimming whitespace and dropping empty values.
func cfgStrings(cfg map[string]any, key string) []string {
	raw, ok := cfg[key].([]any)
	if !ok {
		// Also accept a single string for forms that submit only one value.
		if s := cfgString(cfg, key); s != "" {
			return []string{s}
		}
		return nil
	}
	out := make([]string, 0, len(raw))
	for _, v := range raw {
		s, ok := v.(string)
		if !ok {
			continue
		}
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// cfgMap reads a string map, such as custom HTTP headers. It trims keys and values
// and drops empty keys.
func cfgMap(cfg map[string]any, key string) map[string]string {
	raw, ok := cfg[key].(map[string]any)
	if !ok {
		return nil
	}
	out := make(map[string]string, len(raw))
	for k, v := range raw {
		k = strings.TrimSpace(k)
		if k == "" {
			continue
		}
		s, ok := v.(string)
		if !ok {
			continue
		}
		out[k] = s
	}
	return out
}
