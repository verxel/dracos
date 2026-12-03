package notify

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
)

// weComMarkdownLimit is the hard limit, in bytes rather than characters, for
// Work WeChat group bot Markdown content. It is the tightest limit of the six
// channels and the main reason TruncateBytes exists.
const weComMarkdownLimit = 4096

// weComChannel implements Work WeChat group bots.
//
// Platform details:
//   - Authentication uses a key in the URL; signing is unsupported, so the webhook
//     URL itself is the credential.
//   - Markdown content is limited to 4096 **bytes**. Oversized requests are rejected
//     as a whole rather than truncated, so the client must truncate them first.
//   - The rate limit is 20 messages per minute; the client enforces it as well.
type weComChannel struct{}

func (weComChannel) Kind() string { return KindWeCom }

func (weComChannel) DefaultRatePerMin() int { return 20 }

// Work WeChat has one credential: the key in the webhook URL. It does not support
// signing, so the entire URL is the credential and no other field needs masking.
func (weComChannel) SecretKeys() []string { return []string{"webhook"} }

// The webhook is both the destination and the credential, so changing it cannot
// leave a separate credential behind.
func (weComChannel) DestinationKeys() []string { return []string{"webhook"} }

func (weComChannel) Validate(cfg map[string]any) error {
	hook := cfgString(cfg, "webhook")
	if hook == "" {
		return errors.New("Missing webhook URL")
	}
	if err := validateHTTPURL(hook); err != nil {
		return fmt.Errorf("Invalid webhook URL: %w", err)
	}
	return nil
}

func (c weComChannel) Send(ctx context.Context, cfg map[string]any, m Message) (int, error) {
	if err := c.Validate(cfg); err != nil {
		return 0, Permanent(err)
	}
	// A digest can be long (50 items, one line each, plus the header) and easily exceed
	// 4096 bytes. Truncate here instead of relying on a platform rejection: rejection
	// would lose the whole batch, while truncation can deliver the first several items.
	content, kept := markdownBody(m, weComMarkdownLimit)
	payload := map[string]any{
		"msgtype":  "markdown",
		"markdown": map[string]any{"content": content},
	}
	raw, err := doJSON(ctx, "POST", cfgString(cfg, "webhook"), nil, payload)
	if err != nil {
		return 0, err
	}
	var res struct {
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
	}
	if err := json.Unmarshal(raw, &res); err != nil {
		return 0, fmt.Errorf("Failed to parse WeCom response: %w (%s)", err, snippet(raw))
	}
	if res.ErrCode != 0 {
		// 45009 means the API call exceeded its rate limit. The platform's rate window
		// rolls forward, so retrying with backoff can work. Reaching this point means
		// the client's rate_per_min is too aggressive; retrying is a fallback, and the
		// proper fix is to lower the channel's rate limit.
		if res.ErrCode == 45009 {
			return 0, fmt.Errorf("WeCom rate limited %d: %s", res.ErrCode, res.ErrMsg)
		}
		// 93000 means the webhook key is invalid. This is a permanent failure; retries
		// will not fix it.
		return 0, Permanent(fmt.Errorf("WeCom returned error %d: %s", res.ErrCode, res.ErrMsg))
	}
	return kept, nil
}
