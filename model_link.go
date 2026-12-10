/*
Linkbreakers API

The Linkbreakers REST API: links, QR codes, workflows, visitors and analytics, as JSON over HTTPS. Send a workspace API token as `Authorization: Bearer <token>`.  ## Entry points  `GET https://api.linkbreakers.com/` and `GET https://api.linkbreakers.com/v1` answer without credentials with the API's name, version and links. This document is served at `https://api.linkbreakers.com/openapi.json`.  ## Rate limits  Every response describes where the caller stands in the IETF `RateLimit-Policy` and `RateLimit` header fields (draft-ietf-httpapi-ratelimit-headers), and in `RateLimit-Limit`, `RateLimit-Remaining`, `RateLimit-Reset` and `X-RateLimit-Limit`, `X-RateLimit-Remaining`, `X-RateLimit-Reset` (a Unix timestamp) for clients that read those. A request past the limit gets `429 Too Many Requests` with `Retry-After` in seconds.  - Workspace API token: 720 requests per 60 seconds, per token. - Dashboard session or OAuth token: 600 requests per 60 seconds, per token. - No credentials: 300 requests per 60 seconds, per client IP.  Each plan also includes a number of API calls per billing cycle. Past it, calls answer `429` with the code `MAX_PUBLIC_API_QUERIED_REACHED` until the cycle renews or the plan changes.  ## Pagination  Every list pages with opaque cursors (AIP-158). Pass `pageSize`, then send the `nextPageToken` of each response back as `pageToken` (or its alias `cursor`) to get the next page. An empty or absent `nextPageToken` means the list is complete. Each list operation describes this in `x-pagination`.  ## Batches and background jobs  `POST /v1/links/bulk` creates up to 250 links in one transactional request; `POST /v1/links/batch` takes the same links as a bare JSON array. `POST /v1/links/bulk/jobs` accepts the same batch and answers `202 Accepted` at once with a link job and a `Location` header; poll `GET /v1/links/jobs/{id}` until `status` is `LINK_JOB_STATUS_SUCCEEDED` (the created link ids are in `linksBulkCreate.linkIds`) or `LINK_JOB_STATUS_FAILED` (`error` says why, and nothing was created). Link jobs can be read for 24 hours after they finish.  ## Paused workspaces  A free workspace whose members have not verified any email address is paused 7 days after sign-up. Its calls then answer `403` with the code `WORKSPACE_UNVERIFIED` and change nothing; QR codes and links keep working for visitors. To lift the pause, ask the workspace owner to verify their email: `POST /v1/members/email-verification` sends the verification email again, and works while the workspace is paused. `unverifiedPauseAt` on the workspace says when the pause starts.  ## Versioning and deprecation  The version is in the path: every operation lives under `/v1`. Within a version, changes are additive only: new operations, new optional request fields, new response fields and new enum values. Clients should ignore fields and enum values they do not know. Anything that would break an existing client ships under a new path version instead.  An operation is retired in two steps. First it is deprecated: it keeps working, is flagged `deprecated: true` in this document, and every response carries a `Deprecation` header field (RFC 9745) with the time it was deprecated and a `Link` with `rel=\"deprecation\"` to the policy. Then, at least 180 days later, it may be removed; that date is announced in advance in a `Sunset` header field (RFC 8594) and as `x-sunset` on the operation. The full policy: https://linkbreakers.com/help/article/api-versioning-and-deprecation-policy  A renamed operation keeps answering its former path while clients still call it, until that path's sunset at the latest: a former path no client calls for 14 days is removed. Responses on a former path carry the same `Deprecation`, `Sunset` and `Link` header fields; this document lists only the current path, and the policy lists the former paths that still answer.  ## Idempotent retries  Every POST, PUT and PATCH accepts an optional `Idempotency-Key` header (draft-ietf-httpapi-idempotency-key-header). Send a new unique value, such as a UUID, with each logical request and reuse it only to retry that request. A retry with the same key and the same request returns the first response, marked `Idempotent-Replayed: true`, instead of running again. Keys are scoped to the token and kept for 24 hours. The same key with a different request is refused with `422`, and a retry while the first request is still running gets `409` with `Retry-After`. Server errors (5xx) and refusals such as 401, 403 and 429 are not stored, so retrying them runs the request again.  ## Identifying your client  Send a `Linkbreakers-Client` request header saying which client made the call: `<client>/<version> (<details>)`, for example `my-integration/1.2.0 (python 3.12; linux)`. The official SDKs, the CLI and the MCP bridge set it for you, as `sdk-python/2.3.1 (python 3.12.4; linux)` or `cli/1.4.0 (darwin arm64)`. It is optional and changes nothing about how a request is handled; it tells us which clients and versions are in use, so we know what can be retired and what to fix first. Keep the details short and free of personal data. Browsers may send it too: it is allowed by CORS.

API version: 1.207.0
*/

// Code generated by OpenAPI Generator (https://openapi-generator.tech); DO NOT EDIT.

package linkbreakers

import (
	"encoding/json"
	"time"
)

// checks if the Link type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &Link{}

// Link A shortlink and its QR code, with the workflow that runs when someone scans or clicks it. Holds its destination, settings and analytics metadata.
type Link struct {
	// When the link was created.
	CreatedAt *time.Time `json:"createdAt,omitempty"`
	// The custom domain that is used to access the link. Use the include parameter when available to include the custom domain in the response.
	CustomDomain *CustomDomain `json:"customDomain,omitempty"`
	// The ID of the custom domain (UUID). This is the custom domain that is used to access the link. If not defined, the link will be accessed using the default domain.
	CustomDomainId *string `json:"customDomainId,omitempty"`
	// The ID of the directory this link belongs to (UUID). If not set, the link is at the root level (not in any directory).
	DirectoryId *string `json:"directoryId,omitempty"`
	// The short URL that opens the link: what its QR code holds and what you share.
	Entrypoint *string `json:"entrypoint,omitempty"`
	// How many times the link has been opened, by a scan or a click. This number is counted in the background: a new scan can take up to about two minutes to show here.
	EventCount *int64 `json:"eventCount,omitempty"`
	// Where visitors are sent once the link has expired. Empty serves the built-in expired page instead.
	ExpiredDestination *string `json:"expiredDestination,omitempty"`
	// When the link stops resolving. Empty means it never expires. Must be in the future. Once it passes the link is removed from the workspace and only the expired destination is served.
	ExpiresAt *time.Time `json:"expiresAt,omitempty"`
	FallbackDestination *string `json:"fallbackDestination,omitempty"`
	Id *string `json:"id,omitempty"`
	// A map of string key-value pairs. All values must be strings. Nested objects or arrays are not supported. Maximum of 50 keys.
	Metadata map[string]string `json:"metadata,omitempty"`
	Name *string `json:"name,omitempty"`
	// The page theme configuration for this link. Use the include parameter with \"pageTheme\" to include page theme data in the response.
	PageTheme *PageTheme `json:"pageTheme,omitempty"`
	// The ID of the page theme for this link (UUID).
	PageThemeId *string `json:"pageThemeId,omitempty"`
	// The page theme template this link's styling was applied from (UUID).  Empty when the theme was styled by hand rather than taken from a template. Set when a template is applied, and unchanged by later edits, so it records where the look came from rather than what it is now.
	PageThemeTemplateId *string `json:"pageThemeTemplateId,omitempty"`
	// What the user is trying to achieve with this link, in one or two sentences.
	Purpose *string `json:"purpose,omitempty"`
	// The custom domain that is used to access the link. Use the include parameter when available to include the custom domain in the response.
	QrcodeDesign *QrcodeDesign `json:"qrcodeDesign,omitempty"`
	// The ID of the link design (UUID). This is the ID of the design that is used to generate the QR Code. If not defined, the design from the QR Code template will be used.
	QrcodeDesignId *string `json:"qrcodeDesignId,omitempty"`
	// Whether the link has a QR code. When false the link has no QR code at all: qrcodeDesignId, qrcodeDesign and qrcodeSignedUrl are empty, and the QR code design endpoints refuse the link until it is turned back on with UpdateLink.
	QrcodeEnabled *bool `json:"qrcodeEnabled,omitempty"`
	// Since when the QR code image has been generating; empty once it is ready. Set after a design change, or after a create that did not wait for it.
	QrcodePendingUpdateSince *time.Time `json:"qrcodePendingUpdateSince,omitempty"`
	// The signed URL for the QR Code image. This URL eventually expires.
	QrcodeSignedUrl *string `json:"qrcodeSignedUrl,omitempty"`
	// The ID of the design template (UUID). This is the template that is used to generate the first QR Code Design assigned to the link. If not defined, a default QR Code Design will be generated.
	QrcodeTemplateId *string `json:"qrcodeTemplateId,omitempty"`
	// The short link for the link. This is the path attached to the URL, one segment or several (\"menu/lunch\"). It can be defined by the client or generated by the system but is never null. It is unique within a custom domain or Linkbreakers default domain. On a custom domain it can be dynamic, with {name} segments that match any value and save it on the visitor (\"01/09506000134352/10/{batch}\"); see CreateLinkRequest.shortlink for the rules.
	Shortlink *string `json:"shortlink,omitempty"`
	// The tags associated with the link.
	Tags []ApiTag `json:"tags,omitempty"`
	// When the link was last updated.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
	WorkspaceId *string `json:"workspaceId,omitempty"`
}

// NewLink instantiates a new Link object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewLink() *Link {
	this := Link{}
	return &this
}

// NewLinkWithDefaults instantiates a new Link object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewLinkWithDefaults() *Link {
	this := Link{}
	return &this
}

// GetCreatedAt returns the CreatedAt field value if set, zero value otherwise.
func (o *Link) GetCreatedAt() time.Time {
	if o == nil || IsNil(o.CreatedAt) {
		var ret time.Time
		return ret
	}
	return *o.CreatedAt
}

// GetCreatedAtOk returns a tuple with the CreatedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Link) GetCreatedAtOk() (*time.Time, bool) {
	if o == nil || IsNil(o.CreatedAt) {
		return nil, false
	}
	return o.CreatedAt, true
}

// HasCreatedAt returns a boolean if a field has been set.
func (o *Link) HasCreatedAt() bool {
	if o != nil && !IsNil(o.CreatedAt) {
		return true
	}

	return false
}

// SetCreatedAt gets a reference to the given time.Time and assigns it to the CreatedAt field.
func (o *Link) SetCreatedAt(v time.Time) {
	o.CreatedAt = &v
}

// GetCustomDomain returns the CustomDomain field value if set, zero value otherwise.
func (o *Link) GetCustomDomain() CustomDomain {
	if o == nil || IsNil(o.CustomDomain) {
		var ret CustomDomain
		return ret
	}
	return *o.CustomDomain
}

// GetCustomDomainOk returns a tuple with the CustomDomain field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Link) GetCustomDomainOk() (*CustomDomain, bool) {
	if o == nil || IsNil(o.CustomDomain) {
		return nil, false
	}
	return o.CustomDomain, true
}

// HasCustomDomain returns a boolean if a field has been set.
func (o *Link) HasCustomDomain() bool {
	if o != nil && !IsNil(o.CustomDomain) {
		return true
	}

	return false
}

// SetCustomDomain gets a reference to the given CustomDomain and assigns it to the CustomDomain field.
func (o *Link) SetCustomDomain(v CustomDomain) {
	o.CustomDomain = &v
}

// GetCustomDomainId returns the CustomDomainId field value if set, zero value otherwise.
func (o *Link) GetCustomDomainId() string {
	if o == nil || IsNil(o.CustomDomainId) {
		var ret string
		return ret
	}
	return *o.CustomDomainId
}

// GetCustomDomainIdOk returns a tuple with the CustomDomainId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Link) GetCustomDomainIdOk() (*string, bool) {
	if o == nil || IsNil(o.CustomDomainId) {
		return nil, false
	}
	return o.CustomDomainId, true
}

// HasCustomDomainId returns a boolean if a field has been set.
func (o *Link) HasCustomDomainId() bool {
	if o != nil && !IsNil(o.CustomDomainId) {
		return true
	}

	return false
}

// SetCustomDomainId gets a reference to the given string and assigns it to the CustomDomainId field.
func (o *Link) SetCustomDomainId(v string) {
	o.CustomDomainId = &v
}

// GetDirectoryId returns the DirectoryId field value if set, zero value otherwise.
func (o *Link) GetDirectoryId() string {
	if o == nil || IsNil(o.DirectoryId) {
		var ret string
		return ret
	}
	return *o.DirectoryId
}

// GetDirectoryIdOk returns a tuple with the DirectoryId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Link) GetDirectoryIdOk() (*string, bool) {
	if o == nil || IsNil(o.DirectoryId) {
		return nil, false
	}
	return o.DirectoryId, true
}

// HasDirectoryId returns a boolean if a field has been set.
func (o *Link) HasDirectoryId() bool {
	if o != nil && !IsNil(o.DirectoryId) {
		return true
	}

	return false
}

// SetDirectoryId gets a reference to the given string and assigns it to the DirectoryId field.
func (o *Link) SetDirectoryId(v string) {
	o.DirectoryId = &v
}

// GetEntrypoint returns the Entrypoint field value if set, zero value otherwise.
func (o *Link) GetEntrypoint() string {
	if o == nil || IsNil(o.Entrypoint) {
		var ret string
		return ret
	}
	return *o.Entrypoint
}

// GetEntrypointOk returns a tuple with the Entrypoint field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Link) GetEntrypointOk() (*string, bool) {
	if o == nil || IsNil(o.Entrypoint) {
		return nil, false
	}
	return o.Entrypoint, true
}

// HasEntrypoint returns a boolean if a field has been set.
func (o *Link) HasEntrypoint() bool {
	if o != nil && !IsNil(o.Entrypoint) {
		return true
	}

	return false
}

// SetEntrypoint gets a reference to the given string and assigns it to the Entrypoint field.
func (o *Link) SetEntrypoint(v string) {
	o.Entrypoint = &v
}

// GetEventCount returns the EventCount field value if set, zero value otherwise.
func (o *Link) GetEventCount() int64 {
	if o == nil || IsNil(o.EventCount) {
		var ret int64
		return ret
	}
	return *o.EventCount
}

// GetEventCountOk returns a tuple with the EventCount field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Link) GetEventCountOk() (*int64, bool) {
	if o == nil || IsNil(o.EventCount) {
		return nil, false
	}
	return o.EventCount, true
}

// HasEventCount returns a boolean if a field has been set.
func (o *Link) HasEventCount() bool {
	if o != nil && !IsNil(o.EventCount) {
		return true
	}

	return false
}

// SetEventCount gets a reference to the given int64 and assigns it to the EventCount field.
func (o *Link) SetEventCount(v int64) {
	o.EventCount = &v
}

// GetExpiredDestination returns the ExpiredDestination field value if set, zero value otherwise.
func (o *Link) GetExpiredDestination() string {
	if o == nil || IsNil(o.ExpiredDestination) {
		var ret string
		return ret
	}
	return *o.ExpiredDestination
}

// GetExpiredDestinationOk returns a tuple with the ExpiredDestination field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Link) GetExpiredDestinationOk() (*string, bool) {
	if o == nil || IsNil(o.ExpiredDestination) {
		return nil, false
	}
	return o.ExpiredDestination, true
}

// HasExpiredDestination returns a boolean if a field has been set.
func (o *Link) HasExpiredDestination() bool {
	if o != nil && !IsNil(o.ExpiredDestination) {
		return true
	}

	return false
}

// SetExpiredDestination gets a reference to the given string and assigns it to the ExpiredDestination field.
func (o *Link) SetExpiredDestination(v string) {
	o.ExpiredDestination = &v
}

// GetExpiresAt returns the ExpiresAt field value if set, zero value otherwise.
func (o *Link) GetExpiresAt() time.Time {
	if o == nil || IsNil(o.ExpiresAt) {
		var ret time.Time
		return ret
	}
	return *o.ExpiresAt
}

// GetExpiresAtOk returns a tuple with the ExpiresAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Link) GetExpiresAtOk() (*time.Time, bool) {
	if o == nil || IsNil(o.ExpiresAt) {
		return nil, false
	}
	return o.ExpiresAt, true
}

// HasExpiresAt returns a boolean if a field has been set.
func (o *Link) HasExpiresAt() bool {
	if o != nil && !IsNil(o.ExpiresAt) {
		return true
	}

	return false
}

// SetExpiresAt gets a reference to the given time.Time and assigns it to the ExpiresAt field.
func (o *Link) SetExpiresAt(v time.Time) {
	o.ExpiresAt = &v
}

// GetFallbackDestination returns the FallbackDestination field value if set, zero value otherwise.
func (o *Link) GetFallbackDestination() string {
	if o == nil || IsNil(o.FallbackDestination) {
		var ret string
		return ret
	}
	return *o.FallbackDestination
}

// GetFallbackDestinationOk returns a tuple with the FallbackDestination field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Link) GetFallbackDestinationOk() (*string, bool) {
	if o == nil || IsNil(o.FallbackDestination) {
		return nil, false
	}
	return o.FallbackDestination, true
}

// HasFallbackDestination returns a boolean if a field has been set.
func (o *Link) HasFallbackDestination() bool {
	if o != nil && !IsNil(o.FallbackDestination) {
		return true
	}

	return false
}

// SetFallbackDestination gets a reference to the given string and assigns it to the FallbackDestination field.
func (o *Link) SetFallbackDestination(v string) {
	o.FallbackDestination = &v
}

// GetId returns the Id field value if set, zero value otherwise.
func (o *Link) GetId() string {
	if o == nil || IsNil(o.Id) {
		var ret string
		return ret
	}
	return *o.Id
}

// GetIdOk returns a tuple with the Id field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Link) GetIdOk() (*string, bool) {
	if o == nil || IsNil(o.Id) {
		return nil, false
	}
	return o.Id, true
}

// HasId returns a boolean if a field has been set.
func (o *Link) HasId() bool {
	if o != nil && !IsNil(o.Id) {
		return true
	}

	return false
}

// SetId gets a reference to the given string and assigns it to the Id field.
func (o *Link) SetId(v string) {
	o.Id = &v
}

// GetMetadata returns the Metadata field value if set, zero value otherwise.
func (o *Link) GetMetadata() map[string]string {
	if o == nil || IsNil(o.Metadata) {
		var ret map[string]string
		return ret
	}
	return o.Metadata
}

// GetMetadataOk returns a tuple with the Metadata field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Link) GetMetadataOk() (map[string]string, bool) {
	if o == nil || IsNil(o.Metadata) {
		return map[string]string{}, false
	}
	return o.Metadata, true
}

// HasMetadata returns a boolean if a field has been set.
func (o *Link) HasMetadata() bool {
	if o != nil && !IsNil(o.Metadata) {
		return true
	}

	return false
}

// SetMetadata gets a reference to the given map[string]string and assigns it to the Metadata field.
func (o *Link) SetMetadata(v map[string]string) {
	o.Metadata = v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *Link) GetName() string {
	if o == nil || IsNil(o.Name) {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Link) GetNameOk() (*string, bool) {
	if o == nil || IsNil(o.Name) {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *Link) HasName() bool {
	if o != nil && !IsNil(o.Name) {
		return true
	}

	return false
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *Link) SetName(v string) {
	o.Name = &v
}

// GetPageTheme returns the PageTheme field value if set, zero value otherwise.
func (o *Link) GetPageTheme() PageTheme {
	if o == nil || IsNil(o.PageTheme) {
		var ret PageTheme
		return ret
	}
	return *o.PageTheme
}

// GetPageThemeOk returns a tuple with the PageTheme field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Link) GetPageThemeOk() (*PageTheme, bool) {
	if o == nil || IsNil(o.PageTheme) {
		return nil, false
	}
	return o.PageTheme, true
}

// HasPageTheme returns a boolean if a field has been set.
func (o *Link) HasPageTheme() bool {
	if o != nil && !IsNil(o.PageTheme) {
		return true
	}

	return false
}

// SetPageTheme gets a reference to the given PageTheme and assigns it to the PageTheme field.
func (o *Link) SetPageTheme(v PageTheme) {
	o.PageTheme = &v
}

// GetPageThemeId returns the PageThemeId field value if set, zero value otherwise.
func (o *Link) GetPageThemeId() string {
	if o == nil || IsNil(o.PageThemeId) {
		var ret string
		return ret
	}
	return *o.PageThemeId
}

// GetPageThemeIdOk returns a tuple with the PageThemeId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Link) GetPageThemeIdOk() (*string, bool) {
	if o == nil || IsNil(o.PageThemeId) {
		return nil, false
	}
	return o.PageThemeId, true
}

// HasPageThemeId returns a boolean if a field has been set.
func (o *Link) HasPageThemeId() bool {
	if o != nil && !IsNil(o.PageThemeId) {
		return true
	}

	return false
}

// SetPageThemeId gets a reference to the given string and assigns it to the PageThemeId field.
func (o *Link) SetPageThemeId(v string) {
	o.PageThemeId = &v
}

// GetPageThemeTemplateId returns the PageThemeTemplateId field value if set, zero value otherwise.
func (o *Link) GetPageThemeTemplateId() string {
	if o == nil || IsNil(o.PageThemeTemplateId) {
		var ret string
		return ret
	}
	return *o.PageThemeTemplateId
}

// GetPageThemeTemplateIdOk returns a tuple with the PageThemeTemplateId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Link) GetPageThemeTemplateIdOk() (*string, bool) {
	if o == nil || IsNil(o.PageThemeTemplateId) {
		return nil, false
	}
	return o.PageThemeTemplateId, true
}

// HasPageThemeTemplateId returns a boolean if a field has been set.
func (o *Link) HasPageThemeTemplateId() bool {
	if o != nil && !IsNil(o.PageThemeTemplateId) {
		return true
	}

	return false
}

// SetPageThemeTemplateId gets a reference to the given string and assigns it to the PageThemeTemplateId field.
func (o *Link) SetPageThemeTemplateId(v string) {
	o.PageThemeTemplateId = &v
}

// GetPurpose returns the Purpose field value if set, zero value otherwise.
func (o *Link) GetPurpose() string {
	if o == nil || IsNil(o.Purpose) {
		var ret string
		return ret
	}
	return *o.Purpose
}

// GetPurposeOk returns a tuple with the Purpose field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Link) GetPurposeOk() (*string, bool) {
	if o == nil || IsNil(o.Purpose) {
		return nil, false
	}
	return o.Purpose, true
}

// HasPurpose returns a boolean if a field has been set.
func (o *Link) HasPurpose() bool {
	if o != nil && !IsNil(o.Purpose) {
		return true
	}

	return false
}

// SetPurpose gets a reference to the given string and assigns it to the Purpose field.
func (o *Link) SetPurpose(v string) {
	o.Purpose = &v
}

// GetQrcodeDesign returns the QrcodeDesign field value if set, zero value otherwise.
func (o *Link) GetQrcodeDesign() QrcodeDesign {
	if o == nil || IsNil(o.QrcodeDesign) {
		var ret QrcodeDesign
		return ret
	}
	return *o.QrcodeDesign
}

// GetQrcodeDesignOk returns a tuple with the QrcodeDesign field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Link) GetQrcodeDesignOk() (*QrcodeDesign, bool) {
	if o == nil || IsNil(o.QrcodeDesign) {
		return nil, false
	}
	return o.QrcodeDesign, true
}

// HasQrcodeDesign returns a boolean if a field has been set.
func (o *Link) HasQrcodeDesign() bool {
	if o != nil && !IsNil(o.QrcodeDesign) {
		return true
	}

	return false
}

// SetQrcodeDesign gets a reference to the given QrcodeDesign and assigns it to the QrcodeDesign field.
func (o *Link) SetQrcodeDesign(v QrcodeDesign) {
	o.QrcodeDesign = &v
}

// GetQrcodeDesignId returns the QrcodeDesignId field value if set, zero value otherwise.
func (o *Link) GetQrcodeDesignId() string {
	if o == nil || IsNil(o.QrcodeDesignId) {
		var ret string
		return ret
	}
	return *o.QrcodeDesignId
}

// GetQrcodeDesignIdOk returns a tuple with the QrcodeDesignId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Link) GetQrcodeDesignIdOk() (*string, bool) {
	if o == nil || IsNil(o.QrcodeDesignId) {
		return nil, false
	}
	return o.QrcodeDesignId, true
}

// HasQrcodeDesignId returns a boolean if a field has been set.
func (o *Link) HasQrcodeDesignId() bool {
	if o != nil && !IsNil(o.QrcodeDesignId) {
		return true
	}

	return false
}

// SetQrcodeDesignId gets a reference to the given string and assigns it to the QrcodeDesignId field.
func (o *Link) SetQrcodeDesignId(v string) {
	o.QrcodeDesignId = &v
}

// GetQrcodeEnabled returns the QrcodeEnabled field value if set, zero value otherwise.
func (o *Link) GetQrcodeEnabled() bool {
	if o == nil || IsNil(o.QrcodeEnabled) {
		var ret bool
		return ret
	}
	return *o.QrcodeEnabled
}

// GetQrcodeEnabledOk returns a tuple with the QrcodeEnabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Link) GetQrcodeEnabledOk() (*bool, bool) {
	if o == nil || IsNil(o.QrcodeEnabled) {
		return nil, false
	}
	return o.QrcodeEnabled, true
}

// HasQrcodeEnabled returns a boolean if a field has been set.
func (o *Link) HasQrcodeEnabled() bool {
	if o != nil && !IsNil(o.QrcodeEnabled) {
		return true
	}

	return false
}

// SetQrcodeEnabled gets a reference to the given bool and assigns it to the QrcodeEnabled field.
func (o *Link) SetQrcodeEnabled(v bool) {
	o.QrcodeEnabled = &v
}

// GetQrcodePendingUpdateSince returns the QrcodePendingUpdateSince field value if set, zero value otherwise.
func (o *Link) GetQrcodePendingUpdateSince() time.Time {
	if o == nil || IsNil(o.QrcodePendingUpdateSince) {
		var ret time.Time
		return ret
	}
	return *o.QrcodePendingUpdateSince
}

// GetQrcodePendingUpdateSinceOk returns a tuple with the QrcodePendingUpdateSince field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Link) GetQrcodePendingUpdateSinceOk() (*time.Time, bool) {
	if o == nil || IsNil(o.QrcodePendingUpdateSince) {
		return nil, false
	}
	return o.QrcodePendingUpdateSince, true
}

// HasQrcodePendingUpdateSince returns a boolean if a field has been set.
func (o *Link) HasQrcodePendingUpdateSince() bool {
	if o != nil && !IsNil(o.QrcodePendingUpdateSince) {
		return true
	}

	return false
}

// SetQrcodePendingUpdateSince gets a reference to the given time.Time and assigns it to the QrcodePendingUpdateSince field.
func (o *Link) SetQrcodePendingUpdateSince(v time.Time) {
	o.QrcodePendingUpdateSince = &v
}

// GetQrcodeSignedUrl returns the QrcodeSignedUrl field value if set, zero value otherwise.
func (o *Link) GetQrcodeSignedUrl() string {
	if o == nil || IsNil(o.QrcodeSignedUrl) {
		var ret string
		return ret
	}
	return *o.QrcodeSignedUrl
}

// GetQrcodeSignedUrlOk returns a tuple with the QrcodeSignedUrl field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Link) GetQrcodeSignedUrlOk() (*string, bool) {
	if o == nil || IsNil(o.QrcodeSignedUrl) {
		return nil, false
	}
	return o.QrcodeSignedUrl, true
}

// HasQrcodeSignedUrl returns a boolean if a field has been set.
func (o *Link) HasQrcodeSignedUrl() bool {
	if o != nil && !IsNil(o.QrcodeSignedUrl) {
		return true
	}

	return false
}

// SetQrcodeSignedUrl gets a reference to the given string and assigns it to the QrcodeSignedUrl field.
func (o *Link) SetQrcodeSignedUrl(v string) {
	o.QrcodeSignedUrl = &v
}

// GetQrcodeTemplateId returns the QrcodeTemplateId field value if set, zero value otherwise.
func (o *Link) GetQrcodeTemplateId() string {
	if o == nil || IsNil(o.QrcodeTemplateId) {
		var ret string
		return ret
	}
	return *o.QrcodeTemplateId
}

// GetQrcodeTemplateIdOk returns a tuple with the QrcodeTemplateId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Link) GetQrcodeTemplateIdOk() (*string, bool) {
	if o == nil || IsNil(o.QrcodeTemplateId) {
		return nil, false
	}
	return o.QrcodeTemplateId, true
}

// HasQrcodeTemplateId returns a boolean if a field has been set.
func (o *Link) HasQrcodeTemplateId() bool {
	if o != nil && !IsNil(o.QrcodeTemplateId) {
		return true
	}

	return false
}

// SetQrcodeTemplateId gets a reference to the given string and assigns it to the QrcodeTemplateId field.
func (o *Link) SetQrcodeTemplateId(v string) {
	o.QrcodeTemplateId = &v
}

// GetShortlink returns the Shortlink field value if set, zero value otherwise.
func (o *Link) GetShortlink() string {
	if o == nil || IsNil(o.Shortlink) {
		var ret string
		return ret
	}
	return *o.Shortlink
}

// GetShortlinkOk returns a tuple with the Shortlink field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Link) GetShortlinkOk() (*string, bool) {
	if o == nil || IsNil(o.Shortlink) {
		return nil, false
	}
	return o.Shortlink, true
}

// HasShortlink returns a boolean if a field has been set.
func (o *Link) HasShortlink() bool {
	if o != nil && !IsNil(o.Shortlink) {
		return true
	}

	return false
}

// SetShortlink gets a reference to the given string and assigns it to the Shortlink field.
func (o *Link) SetShortlink(v string) {
	o.Shortlink = &v
}

// GetTags returns the Tags field value if set, zero value otherwise.
func (o *Link) GetTags() []ApiTag {
	if o == nil || IsNil(o.Tags) {
		var ret []ApiTag
		return ret
	}
	return o.Tags
}

// GetTagsOk returns a tuple with the Tags field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Link) GetTagsOk() ([]ApiTag, bool) {
	if o == nil || IsNil(o.Tags) {
		return nil, false
	}
	return o.Tags, true
}

// HasTags returns a boolean if a field has been set.
func (o *Link) HasTags() bool {
	if o != nil && !IsNil(o.Tags) {
		return true
	}

	return false
}

// SetTags gets a reference to the given []ApiTag and assigns it to the Tags field.
func (o *Link) SetTags(v []ApiTag) {
	o.Tags = v
}

// GetUpdatedAt returns the UpdatedAt field value if set, zero value otherwise.
func (o *Link) GetUpdatedAt() time.Time {
	if o == nil || IsNil(o.UpdatedAt) {
		var ret time.Time
		return ret
	}
	return *o.UpdatedAt
}

// GetUpdatedAtOk returns a tuple with the UpdatedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Link) GetUpdatedAtOk() (*time.Time, bool) {
	if o == nil || IsNil(o.UpdatedAt) {
		return nil, false
	}
	return o.UpdatedAt, true
}

// HasUpdatedAt returns a boolean if a field has been set.
func (o *Link) HasUpdatedAt() bool {
	if o != nil && !IsNil(o.UpdatedAt) {
		return true
	}

	return false
}

// SetUpdatedAt gets a reference to the given time.Time and assigns it to the UpdatedAt field.
func (o *Link) SetUpdatedAt(v time.Time) {
	o.UpdatedAt = &v
}

// GetWorkspaceId returns the WorkspaceId field value if set, zero value otherwise.
func (o *Link) GetWorkspaceId() string {
	if o == nil || IsNil(o.WorkspaceId) {
		var ret string
		return ret
	}
	return *o.WorkspaceId
}

// GetWorkspaceIdOk returns a tuple with the WorkspaceId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Link) GetWorkspaceIdOk() (*string, bool) {
	if o == nil || IsNil(o.WorkspaceId) {
		return nil, false
	}
	return o.WorkspaceId, true
}

// HasWorkspaceId returns a boolean if a field has been set.
func (o *Link) HasWorkspaceId() bool {
	if o != nil && !IsNil(o.WorkspaceId) {
		return true
	}

	return false
}

// SetWorkspaceId gets a reference to the given string and assigns it to the WorkspaceId field.
func (o *Link) SetWorkspaceId(v string) {
	o.WorkspaceId = &v
}

func (o Link) MarshalJSON() ([]byte, error) {
	toSerialize,err := o.ToMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o Link) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.CreatedAt) {
		toSerialize["createdAt"] = o.CreatedAt
	}
	if !IsNil(o.CustomDomain) {
		toSerialize["customDomain"] = o.CustomDomain
	}
	if !IsNil(o.CustomDomainId) {
		toSerialize["customDomainId"] = o.CustomDomainId
	}
	if !IsNil(o.DirectoryId) {
		toSerialize["directoryId"] = o.DirectoryId
	}
	if !IsNil(o.Entrypoint) {
		toSerialize["entrypoint"] = o.Entrypoint
	}
	if !IsNil(o.EventCount) {
		toSerialize["eventCount"] = o.EventCount
	}
	if !IsNil(o.ExpiredDestination) {
		toSerialize["expiredDestination"] = o.ExpiredDestination
	}
	if !IsNil(o.ExpiresAt) {
		toSerialize["expiresAt"] = o.ExpiresAt
	}
	if !IsNil(o.FallbackDestination) {
		toSerialize["fallbackDestination"] = o.FallbackDestination
	}
	if !IsNil(o.Id) {
		toSerialize["id"] = o.Id
	}
	if !IsNil(o.Metadata) {
		toSerialize["metadata"] = o.Metadata
	}
	if !IsNil(o.Name) {
		toSerialize["name"] = o.Name
	}
	if !IsNil(o.PageTheme) {
		toSerialize["pageTheme"] = o.PageTheme
	}
	if !IsNil(o.PageThemeId) {
		toSerialize["pageThemeId"] = o.PageThemeId
	}
	if !IsNil(o.PageThemeTemplateId) {
		toSerialize["pageThemeTemplateId"] = o.PageThemeTemplateId
	}
	if !IsNil(o.Purpose) {
		toSerialize["purpose"] = o.Purpose
	}
	if !IsNil(o.QrcodeDesign) {
		toSerialize["qrcodeDesign"] = o.QrcodeDesign
	}
	if !IsNil(o.QrcodeDesignId) {
		toSerialize["qrcodeDesignId"] = o.QrcodeDesignId
	}
	if !IsNil(o.QrcodeEnabled) {
		toSerialize["qrcodeEnabled"] = o.QrcodeEnabled
	}
	if !IsNil(o.QrcodePendingUpdateSince) {
		toSerialize["qrcodePendingUpdateSince"] = o.QrcodePendingUpdateSince
	}
	if !IsNil(o.QrcodeSignedUrl) {
		toSerialize["qrcodeSignedUrl"] = o.QrcodeSignedUrl
	}
	if !IsNil(o.QrcodeTemplateId) {
		toSerialize["qrcodeTemplateId"] = o.QrcodeTemplateId
	}
	if !IsNil(o.Shortlink) {
		toSerialize["shortlink"] = o.Shortlink
	}
	if !IsNil(o.Tags) {
		toSerialize["tags"] = o.Tags
	}
	if !IsNil(o.UpdatedAt) {
		toSerialize["updatedAt"] = o.UpdatedAt
	}
	if !IsNil(o.WorkspaceId) {
		toSerialize["workspaceId"] = o.WorkspaceId
	}
	return toSerialize, nil
}

type NullableLink struct {
	value *Link
	isSet bool
}

func (v NullableLink) Get() *Link {
	return v.value
}

func (v *NullableLink) Set(val *Link) {
	v.value = val
	v.isSet = true
}

func (v NullableLink) IsSet() bool {
	return v.isSet
}

func (v *NullableLink) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableLink(val *Link) *NullableLink {
	return &NullableLink{value: val, isSet: true}
}

func (v NullableLink) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableLink) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}


