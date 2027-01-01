package protocol

import (
	"fmt"
	"time"
)

// ErrorCode enumerates standard error codes returned by appit-kernel.
type ErrorCode string

const (
	ErrInvalidArgument ErrorCode = "INVALID_ARGUMENT"
	ErrUnauthorized    ErrorCode = "UNAUTHORIZED"
	ErrNotFound        ErrorCode = "NOT_FOUND"
	ErrConflict        ErrorCode = "CONFLICT"
	ErrRateLimited     ErrorCode = "RATE_LIMITED"
	ErrUpstream        ErrorCode = "UPSTREAM_ERROR"
	ErrBudgetExceeded  ErrorCode = "BUDGET_EXCEEDED"
	ErrInternal        ErrorCode = "INTERNAL_ERROR"
)

// APIError matches ErrorResponse in api/openapi.yaml and implements error.
type APIError struct {
	Code    ErrorCode      `json:"code"`
	Message string         `json:"message"`
	Details map[string]any `json:"details,omitempty"`
}

// Error implements the error interface for APIError.
func (e *APIError) Error() string { return fmt.Sprintf("%s: %s", e.Code, e.Message) }

// HealthResponse represents the response payload for the /health endpoint.
type HealthResponse struct {
	Status  string `json:"status"`
	Version string `json:"version,omitempty"`
}

// ModelInfo describes an available LLM model exposed by appit-kernel.
type ModelInfo struct {
	ID            string `json:"id"`
	Provider      string `json:"provider"`
	Name          string `json:"name"`
	SupportsTools bool   `json:"supportsTools,omitempty"`
}

// App represents metadata for an AppIt application workspace.
type App struct {
	ID                string    `json:"id"`
	Name              string    `json:"name"`
	Description       string    `json:"description,omitempty"`
	Version           string    `json:"version"`
	Entry             string    `json:"entry"`
	CurrentSnapshotID string    `json:"currentSnapshotId,omitempty"`
	CreatedAt         time.Time `json:"createdAt"`
	UpdatedAt         time.Time `json:"updatedAt"`
}

// CreateAppRequest is the request payload for creating a new app.
type CreateAppRequest struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Entry       string `json:"entry,omitempty"`
}

// UpdateAppRequest is the request payload for partially updating an app's metadata.
type UpdateAppRequest struct {
	Name        *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
	Entry       *string `json:"entry,omitempty"`
}

// FileEntry describes a file in an app workspace without its contents.
type FileEntry struct {
	Path      string     `json:"path"`
	SizeBytes int64      `json:"sizeBytes"`
	SHA256    string     `json:"sha256"`
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
}

// FileEncoding specifies how FileContent.Content is encoded.
type FileEncoding string

const (
	FileEncodingUTF8   FileEncoding = "UTF8"
	FileEncodingBase64 FileEncoding = "BASE64"
)

// FileContent represents a workspace file's path, content, and encoding.
type FileContent struct {
	Path     string       `json:"path"`
	Content  string       `json:"content"`
	Encoding FileEncoding `json:"encoding,omitempty"`
}

// Snapshot represents an immutable point-in-time snapshot of an app workspace.
type Snapshot struct {
	ID        string    `json:"id"`
	AppID     string    `json:"appId"`
	Message   string    `json:"message"`
	RootHash  string    `json:"rootHash,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}

// FileDiff represents the unified diff for a single file between workspace states.
type FileDiff struct {
	Path   string `json:"path"`
	Status string `json:"status"`
	Patch  string `json:"patch"`
}

// BundleMeta describes a packaged .appit.zip bundle archive for an app.
type BundleMeta struct {
	ID        string    `json:"id"`
	AppID     string    `json:"appId"`
	Version   string    `json:"version"`
	SHA256    string    `json:"sha256"`
	SizeBytes int64     `json:"sizeBytes"`
	CreatedAt time.Time `json:"createdAt"`
}

// Manifest matches api/manifest.schema.json (appit.json v0.1).
type Manifest struct {
	Version     string               `json:"version"`
	ID          string               `json:"id"`
	Name        string               `json:"name"`
	AppVersion  string               `json:"appVersion"`
	Entry       string               `json:"entry"`
	Routing     string               `json:"routing,omitempty"`
	Description string               `json:"description,omitempty"`
	Icon        string               `json:"icon,omitempty"`
	Orientation string               `json:"orientation,omitempty"`
	Targets     []string             `json:"targets,omitempty"`
	Offline     *bool                `json:"offline,omitempty"`
	AllowRemix  *bool                `json:"allowRemix,omitempty"`
	Permissions *ManifestPermissions `json:"permissions,omitempty"`
	Author      *ManifestAuthor      `json:"author,omitempty"`
}

// ManifestPermissions declares the capabilities requested by an app manifest.
type ManifestPermissions struct {
	Network  *NetworkPermission `json:"network,omitempty"`
	Device   []string           `json:"device,omitempty"`
	AIBridge bool               `json:"aiBridge,omitempty"`
}

// NetworkPermission configures outbound network access allowed for an app.
type NetworkPermission struct {
	Enabled        bool     `json:"enabled,omitempty"`
	AllowedOrigins []string `json:"allowedOrigins"`
}

// ManifestAuthor contains attribution metadata for an app manifest.
type ManifestAuthor struct {
	DisplayName string `json:"displayName,omitempty"`
	CreatedWith string `json:"createdWith,omitempty"`
}
