package notify

// Snapshot defines the contract for the notification_events.snapshot JSONB column.
// It is written by the database transaction that stores a finding and read by the
// server's delivery engine and filter matcher. It lives in this package because it
// is a notification-domain payload; the database layer serializes it without
// interpreting the fields.
//
// Finding fields are stored redundantly instead of being queried again during
// rendering because a finding may later be renamed or have its severity or status
// changed. Notifications should reflect the **original event**, not a misleading
// later value. This also avoids joining the findings, tasks, and assets tables for
// fan-out and rendering.
type Snapshot struct {
	// Event type: finding_created or finding_status_changed.
	Kind      string  `json:"kind"`
	FindingID int64   `json:"finding_id"`
	TaskID    int64   `json:"task_id"`
	VulnClass string  `json:"vulnclass"`
	Name      string  `json:"name"`
	Severity  string  `json:"severity"`
	Summary   string  `json:"summary"`
	AssetIDs  []int64 `json:"asset_ids"`
	// Non-empty only when kind is finding_status_changed.
	FromStatus string `json:"from_status,omitempty"`
	ToStatus   string `json:"to_status,omitempty"`
}

// Item is a vulnerability to be delivered and rendered by a channel.
type Item struct {
	FindingID int64
	Name      string
	VulnClass string
	Severity  string
	Summary   string
	// Assets contains resolved asset display names, such as a domain or IP. The
	// server fills this field because this package does not access the database.
	Assets []string
	// DetailURL links to the vulnerability details. It is omitted when public_base_url
	// is not configured.
	DetailURL string
	// Used only for status-change events. When both values are set, they are rendered
	// as a status transition.
	FromStatus string
	ToStatus   string
}

// IsStatusChange reports whether this item represents a status-change event.
func (i Item) IsStatusChange() bool { return i.FromStatus != "" || i.ToStatus != "" }

// Title returns the display title for the item. It prefers the manually assigned
// name, falls back to the vulnerability class, and uses a placeholder if both are
// empty so that the title is never blank.
func (i Item) Title() string {
	if i.Name != "" {
		return i.Name
	}
	if i.VulnClass != "" {
		return i.VulnClass
	}
	return "(Unnamed Vulnerability)"
}

// Message contains the complete content for one channel delivery.
type Message struct {
	// Contains one item for a single push or a full batch for a digest. The slice must
	// not be empty; callers must provide at least one item.
	Items []Item
	// When Batch is true, render a digest with a different title, time window, and count.
	Batch bool
	// WindowMinutes is the digest interval in minutes, used only when Batch is true.
	// It is passed explicitly rather than calculated with time.Since during rendering
	// to keep rendering deterministic and easy to test.
	WindowMinutes int
	// HomeURL is the platform dashboard URL (global public_base_url). If empty, no
	// dashboard link is included.
	HomeURL string
	// Limits are the truncation limits to render with; nil means the defaults.
	// A pointer because the zero value is meaningful (no truncation).
	Limits *Limits
}

// Limits are the render-time truncation limits of a message, configured
// globally (see the server's notify_summary_max_runes / notify_assets_max_shown
// settings). In both fields 0 means no truncation; each channel's own length
// cap remains the final guard.
type Limits struct {
	// SummaryRunes is how many characters the summary of a single push is
	// compressed to.
	SummaryRunes int
	// AssetsShown is the maximum number of assets listed per vulnerability.
	AssetsShown int
}

// limits returns the limits to render with, falling back to the defaults when
// none were passed in.
func (m Message) limits() Limits {
	if m.Limits == nil {
		return Limits{SummaryRunes: DefaultMaxSummaryRunes, AssetsShown: DefaultMaxAssetsShown}
	}
	return *m.Limits
}
