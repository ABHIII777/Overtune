package updater

import (
	"context"
	"database/sql"
	"time"
)

const ReminderDelay = 24 * time.Hour

// NativePermissionState mirrors macOS notification authorization status.
type NativePermissionState string

const (
	PermissionNotRequested NativePermissionState = "not_requested"
	PermissionGranted      NativePermissionState = "granted"
	PermissionDenied       NativePermissionState = "denied"
)

// NotificationPreferences holds user-configurable update notification toggles.
type NotificationPreferences struct {
	InAppEnabled     bool                  `json:"inAppEnabled"`
	NativeEnabled    bool                  `json:"nativeEnabled"`
	NativePermission NativePermissionState `json:"nativePermission"`
}

// NotificationState is the authoritative notification state exposed to the UI.
type NotificationState struct {
	ShowInApp             bool                    `json:"showInApp"`
	ReleaseVersion        string                  `json:"releaseVersion"`
	CurrentVersion        string                  `json:"currentVersion"`
	ReleaseTitle          string                  `json:"releaseTitle"`
	ReleaseNotes          string                  `json:"releaseNotes"`
	ReleaseURL            string                  `json:"releaseUrl"`
	FirstDetectedAt       int64                   `json:"firstDetectedAt"`
	LastNotifiedAt        int64                   `json:"lastNotifiedAt"`
	DeferredUntil         int64                   `json:"deferredUntil"`
	DismissedVersion      string                  `json:"dismissedVersion"`
	NativeNotifiedVersion string                  `json:"nativeNotifiedVersion"`
	Preferences           NotificationPreferences `json:"preferences"`
}

type persistedNotificationRow struct {
	inAppEnabled          bool
	nativeEnabled         bool
	nativePermission      NativePermissionState
	releaseVersion        string
	firstDetectedAt       int64
	lastNotifiedAt        int64
	deferredUntil         int64
	dismissedVersion      string
	nativeNotifiedVersion string
}

func defaultPersistedRow() persistedNotificationRow {
	return persistedNotificationRow{
		inAppEnabled:     true,
		nativeEnabled:    true,
		nativePermission: PermissionNotRequested,
	}
}

type notificationStore struct {
	db *sql.DB
}

func newNotificationStore(db *sql.DB) *notificationStore {
	if db == nil {
		return nil
	}
	return &notificationStore{db: db}
}

func (st *notificationStore) load(ctx context.Context) persistedNotificationRow {
	row := defaultPersistedRow()
	if st == nil || st.db == nil {
		return row
	}
	var inApp, native int
	var perm string
	err := st.db.QueryRowContext(ctx, `
		SELECT in_app_enabled, native_enabled, native_permission,
		       release_version, first_detected_at, last_notified_at,
		       deferred_until, dismissed_version, native_notified_version
		FROM update_notifications WHERE id = 1`,
	).Scan(
		&inApp, &native, &perm,
		&row.releaseVersion, &row.firstDetectedAt, &row.lastNotifiedAt,
		&row.deferredUntil, &row.dismissedVersion, &row.nativeNotifiedVersion,
	)
	if err != nil {
		return row
	}
	row.inAppEnabled = inApp != 0
	row.nativeEnabled = native != 0
	switch NativePermissionState(perm) {
	case PermissionGranted, PermissionDenied, PermissionNotRequested:
		row.nativePermission = NativePermissionState(perm)
	}
	return row
}

func (st *notificationStore) save(ctx context.Context, row persistedNotificationRow, nowUnix int64) error {
	if st == nil || st.db == nil {
		return nil
	}
	inApp := 0
	if row.inAppEnabled {
		inApp = 1
	}
	native := 0
	if row.nativeEnabled {
		native = 1
	}
	perm := string(row.nativePermission)
	if perm == "" {
		perm = string(PermissionNotRequested)
	}
	_, err := st.db.ExecContext(ctx, `
		INSERT INTO update_notifications (
			id, in_app_enabled, native_enabled, native_permission,
			release_version, first_detected_at, last_notified_at,
			deferred_until, dismissed_version, native_notified_version, updated_at
		) VALUES (1, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			in_app_enabled = excluded.in_app_enabled,
			native_enabled = excluded.native_enabled,
			native_permission = excluded.native_permission,
			release_version = excluded.release_version,
			first_detected_at = excluded.first_detected_at,
			last_notified_at = excluded.last_notified_at,
			deferred_until = excluded.deferred_until,
			dismissed_version = excluded.dismissed_version,
			native_notified_version = excluded.native_notified_version,
			updated_at = excluded.updated_at`,
		inApp, native, perm,
		row.releaseVersion, row.firstDetectedAt, row.lastNotifiedAt,
		row.deferredUntil, row.dismissedVersion, row.nativeNotifiedVersion, nowUnix,
	)
	return err
}
