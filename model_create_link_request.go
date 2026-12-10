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
	"bytes"
	"fmt"
)

// checks if the CreateLinkRequest type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &CreateLinkRequest{}

// CreateLinkRequest Request to create a new link.
type CreateLinkRequest struct {
	// Enable conversion tracking by preserving lbid in redirect URL. Forced on for a Typeform, Tally, Jotform, Paperform or Google Forms destination, whose integration matches each answer to its visitor by the lbid: false is refused there.
	ConversionTracking *bool `json:"conversionTracking,omitempty"`
	// Optional custom domain ID (UUID). Leave empty to use the default domain.
	CustomDomainId *string `json:"customDomainId,omitempty"`
	// The destination URL to shorten. This field is required.
	Destination string `json:"destination"`
	// Directory to organize this link into. If empty, link is created at root level.
	DirectoryId *string `json:"directoryId,omitempty"`
	// Where visitors are sent once the link has expired. Empty serves the built-in expired page instead.
	ExpiredDestination *string `json:"expiredDestination,omitempty"`
	// When the link stops resolving. Empty means it never expires. Must be in the future. Once it passes the link is removed from the workspace and only the expired destination is served.
	ExpiresAt *time.Time `json:"expiresAt,omitempty"`
	FallbackDestination *string `json:"fallbackDestination,omitempty"`
	// The id to give the link (UUID), to know it before the link exists. Left out, one is generated.
	Id *string `json:"id,omitempty"`
	// A map of string key-value pairs. All values must be strings. Nested objects or arrays are not supported. Maximum of 50 keys.
	Metadata map[string]string `json:"metadata,omitempty"`
	Name *string `json:"name,omitempty"`
	// What the user is trying to achieve with this link, in one or two sentences. The link's assistant conversations read it as context, so it is restated whenever the workflow changes shape.
	Purpose *string `json:"purpose,omitempty"`
	// The QR Code design ID (UUID).
	QrcodeDesignId *string `json:"qrcodeDesignId,omitempty"`
	// Whether the link has a QR code. Defaults to true. When false, the link is created without any QR code: no QR code design is created, no image is generated, qrcodeDesignId stays empty and qrcodeSignedUrl is never set. The shortlink and workflow are unaffected. qrcodeTemplateId is still stored and used if the QR code is turned on later. Cannot be combined with qrcodeDesignId or waitForQrcode=true.
	QrcodeEnabled *bool `json:"qrcodeEnabled,omitempty"`
	QrcodeTemplateId *string `json:"qrcodeTemplateId,omitempty"`
	// The shortlink (URL slug) for the link. If not given, a unique one is generated by the system. It can span several path segments (\"menu/lunch\"); the segment \"steps\" is reserved.  Dynamic slugs: on a custom domain (customDomainId set), a segment written {name} matches any value in that place, so one link answers every address of that shape and each visit saves the value on the visitor as the attribute \"name\", usable in workflow conditions and visitor data from the first step. A variable fills a whole segment and its name starts with a lowercase letter, then lowercase letters, digits or underscores, up to 40 characters. \"p/{serial}\" answers /p/A1B2C3 and saves serial=A1B2C3; \"01/09506000134352/10/{batch}\" answers every batch of a GS1 Digital Link. A link with a fixed slug always wins over a dynamic one for the same address. Errors: DYNAMIC_SLUG_NEEDS_CUSTOM_DOMAIN without a custom domain, DYNAMIC_SLUG_DUPLICATE_VARIABLE when a name appears twice, and DYNAMIC_SLUG_OVERLAPS when another dynamic slug of the domain already matches the same addresses. The link's own QR code encodes the variables literally; render the codes to print, one per value, with POST /v1/links/{id}/qrcode-images:render.
	Shortlink *string `json:"shortlink,omitempty"`
	// List of tags to associate with the link. If a tag doesn't exist, it will be created.
	Tags []string `json:"tags,omitempty"`
	// Wait for the QR code image before answering, and return its URL in qrcodeSignedUrl. The wait is bounded by the request's time limit of a few seconds, and a single link's image is normally ready well within it. When the wait runs out, mostly past the first few links of a bulk request, the link is still created and its image is generated in the background: qrcodeSignedUrl is then empty and qrcodePendingUpdateSince is set. Poll GET /v1/links/{id}?include=qrcodeSignedUrl until qrcodeSignedUrl is filled, usually within seconds. Cannot be combined with qrcodeEnabled=false.
	WaitForQrcode *bool `json:"waitForQrcode,omitempty"`
}

type _CreateLinkRequest CreateLinkRequest

// NewCreateLinkRequest instantiates a new CreateLinkRequest object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewCreateLinkRequest(destination string) *CreateLinkRequest {
	this := CreateLinkRequest{}
	this.Destination = destination
	return &this
}

// NewCreateLinkRequestWithDefaults instantiates a new CreateLinkRequest object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewCreateLinkRequestWithDefaults() *CreateLinkRequest {
	this := CreateLinkRequest{}
	return &this
}

// GetConversionTracking returns the ConversionTracking field value if set, zero value otherwise.
func (o *CreateLinkRequest) GetConversionTracking() bool {
	if o == nil || IsNil(o.ConversionTracking) {
		var ret bool
		return ret
	}
	return *o.ConversionTracking
}

// GetConversionTrackingOk returns a tuple with the ConversionTracking field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateLinkRequest) GetConversionTrackingOk() (*bool, bool) {
	if o == nil || IsNil(o.ConversionTracking) {
		return nil, false
	}
	return o.ConversionTracking, true
}

// HasConversionTracking returns a boolean if a field has been set.
func (o *CreateLinkRequest) HasConversionTracking() bool {
	if o != nil && !IsNil(o.ConversionTracking) {
		return true
	}

	return false
}

// SetConversionTracking gets a reference to the given bool and assigns it to the ConversionTracking field.
func (o *CreateLinkRequest) SetConversionTracking(v bool) {
	o.ConversionTracking = &v
}

// GetCustomDomainId returns the CustomDomainId field value if set, zero value otherwise.
func (o *CreateLinkRequest) GetCustomDomainId() string {
	if o == nil || IsNil(o.CustomDomainId) {
		var ret string
		return ret
	}
	return *o.CustomDomainId
}

// GetCustomDomainIdOk returns a tuple with the CustomDomainId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateLinkRequest) GetCustomDomainIdOk() (*string, bool) {
	if o == nil || IsNil(o.CustomDomainId) {
		return nil, false
	}
	return o.CustomDomainId, true
}

// HasCustomDomainId returns a boolean if a field has been set.
func (o *CreateLinkRequest) HasCustomDomainId() bool {
	if o != nil && !IsNil(o.CustomDomainId) {
		return true
	}

	return false
}

// SetCustomDomainId gets a reference to the given string and assigns it to the CustomDomainId field.
func (o *CreateLinkRequest) SetCustomDomainId(v string) {
	o.CustomDomainId = &v
}

// GetDestination returns the Destination field value
func (o *CreateLinkRequest) GetDestination() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Destination
}

// GetDestinationOk returns a tuple with the Destination field value
// and a boolean to check if the value has been set.
func (o *CreateLinkRequest) GetDestinationOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Destination, true
}

// SetDestination sets field value
func (o *CreateLinkRequest) SetDestination(v string) {
	o.Destination = v
}

// GetDirectoryId returns the DirectoryId field value if set, zero value otherwise.
func (o *CreateLinkRequest) GetDirectoryId() string {
	if o == nil || IsNil(o.DirectoryId) {
		var ret string
		return ret
	}
	return *o.DirectoryId
}

// GetDirectoryIdOk returns a tuple with the DirectoryId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateLinkRequest) GetDirectoryIdOk() (*string, bool) {
	if o == nil || IsNil(o.DirectoryId) {
		return nil, false
	}
	return o.DirectoryId, true
}

// HasDirectoryId returns a boolean if a field has been set.
func (o *CreateLinkRequest) HasDirectoryId() bool {
	if o != nil && !IsNil(o.DirectoryId) {
		return true
	}

	return false
}

// SetDirectoryId gets a reference to the given string and assigns it to the DirectoryId field.
func (o *CreateLinkRequest) SetDirectoryId(v string) {
	o.DirectoryId = &v
}

// GetExpiredDestination returns the ExpiredDestination field value if set, zero value otherwise.
func (o *CreateLinkRequest) GetExpiredDestination() string {
	if o == nil || IsNil(o.ExpiredDestination) {
		var ret string
		return ret
	}
	return *o.ExpiredDestination
}

// GetExpiredDestinationOk returns a tuple with the ExpiredDestination field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateLinkRequest) GetExpiredDestinationOk() (*string, bool) {
	if o == nil || IsNil(o.ExpiredDestination) {
		return nil, false
	}
	return o.ExpiredDestination, true
}

// HasExpiredDestination returns a boolean if a field has been set.
func (o *CreateLinkRequest) HasExpiredDestination() bool {
	if o != nil && !IsNil(o.ExpiredDestination) {
		return true
	}

	return false
}

// SetExpiredDestination gets a reference to the given string and assigns it to the ExpiredDestination field.
func (o *CreateLinkRequest) SetExpiredDestination(v string) {
	o.ExpiredDestination = &v
}

// GetExpiresAt returns the ExpiresAt field value if set, zero value otherwise.
func (o *CreateLinkRequest) GetExpiresAt() time.Time {
	if o == nil || IsNil(o.ExpiresAt) {
		var ret time.Time
		return ret
	}
	return *o.ExpiresAt
}

// GetExpiresAtOk returns a tuple with the ExpiresAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateLinkRequest) GetExpiresAtOk() (*time.Time, bool) {
	if o == nil || IsNil(o.ExpiresAt) {
		return nil, false
	}
	return o.ExpiresAt, true
}

// HasExpiresAt returns a boolean if a field has been set.
func (o *CreateLinkRequest) HasExpiresAt() bool {
	if o != nil && !IsNil(o.ExpiresAt) {
		return true
	}

	return false
}

// SetExpiresAt gets a reference to the given time.Time and assigns it to the ExpiresAt field.
func (o *CreateLinkRequest) SetExpiresAt(v time.Time) {
	o.ExpiresAt = &v
}

// GetFallbackDestination returns the FallbackDestination field value if set, zero value otherwise.
func (o *CreateLinkRequest) GetFallbackDestination() string {
	if o == nil || IsNil(o.FallbackDestination) {
		var ret string
		return ret
	}
	return *o.FallbackDestination
}

// GetFallbackDestinationOk returns a tuple with the FallbackDestination field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateLinkRequest) GetFallbackDestinationOk() (*string, bool) {
	if o == nil || IsNil(o.FallbackDestination) {
		return nil, false
	}
	return o.FallbackDestination, true
}

// HasFallbackDestination returns a boolean if a field has been set.
func (o *CreateLinkRequest) HasFallbackDestination() bool {
	if o != nil && !IsNil(o.FallbackDestination) {
		return true
	}

	return false
}

// SetFallbackDestination gets a reference to the given string and assigns it to the FallbackDestination field.
func (o *CreateLinkRequest) SetFallbackDestination(v string) {
	o.FallbackDestination = &v
}

// GetId returns the Id field value if set, zero value otherwise.
func (o *CreateLinkRequest) GetId() string {
	if o == nil || IsNil(o.Id) {
		var ret string
		return ret
	}
	return *o.Id
}

// GetIdOk returns a tuple with the Id field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateLinkRequest) GetIdOk() (*string, bool) {
	if o == nil || IsNil(o.Id) {
		return nil, false
	}
	return o.Id, true
}

// HasId returns a boolean if a field has been set.
func (o *CreateLinkRequest) HasId() bool {
	if o != nil && !IsNil(o.Id) {
		return true
	}

	return false
}

// SetId gets a reference to the given string and assigns it to the Id field.
func (o *CreateLinkRequest) SetId(v string) {
	o.Id = &v
}

// GetMetadata returns the Metadata field value if set, zero value otherwise.
func (o *CreateLinkRequest) GetMetadata() map[string]string {
	if o == nil || IsNil(o.Metadata) {
		var ret map[string]string
		return ret
	}
	return o.Metadata
}

// GetMetadataOk returns a tuple with the Metadata field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateLinkRequest) GetMetadataOk() (map[string]string, bool) {
	if o == nil || IsNil(o.Metadata) {
		return map[string]string{}, false
	}
	return o.Metadata, true
}

// HasMetadata returns a boolean if a field has been set.
func (o *CreateLinkRequest) HasMetadata() bool {
	if o != nil && !IsNil(o.Metadata) {
		return true
	}

	return false
}

// SetMetadata gets a reference to the given map[string]string and assigns it to the Metadata field.
func (o *CreateLinkRequest) SetMetadata(v map[string]string) {
	o.Metadata = v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *CreateLinkRequest) GetName() string {
	if o == nil || IsNil(o.Name) {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateLinkRequest) GetNameOk() (*string, bool) {
	if o == nil || IsNil(o.Name) {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *CreateLinkRequest) HasName() bool {
	if o != nil && !IsNil(o.Name) {
		return true
	}

	return false
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *CreateLinkRequest) SetName(v string) {
	o.Name = &v
}

// GetPurpose returns the Purpose field value if set, zero value otherwise.
func (o *CreateLinkRequest) GetPurpose() string {
	if o == nil || IsNil(o.Purpose) {
		var ret string
		return ret
	}
	return *o.Purpose
}

// GetPurposeOk returns a tuple with the Purpose field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateLinkRequest) GetPurposeOk() (*string, bool) {
	if o == nil || IsNil(o.Purpose) {
		return nil, false
	}
	return o.Purpose, true
}

// HasPurpose returns a boolean if a field has been set.
func (o *CreateLinkRequest) HasPurpose() bool {
	if o != nil && !IsNil(o.Purpose) {
		return true
	}

	return false
}

// SetPurpose gets a reference to the given string and assigns it to the Purpose field.
func (o *CreateLinkRequest) SetPurpose(v string) {
	o.Purpose = &v
}

// GetQrcodeDesignId returns the QrcodeDesignId field value if set, zero value otherwise.
func (o *CreateLinkRequest) GetQrcodeDesignId() string {
	if o == nil || IsNil(o.QrcodeDesignId) {
		var ret string
		return ret
	}
	return *o.QrcodeDesignId
}

// GetQrcodeDesignIdOk returns a tuple with the QrcodeDesignId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateLinkRequest) GetQrcodeDesignIdOk() (*string, bool) {
	if o == nil || IsNil(o.QrcodeDesignId) {
		return nil, false
	}
	return o.QrcodeDesignId, true
}

// HasQrcodeDesignId returns a boolean if a field has been set.
func (o *CreateLinkRequest) HasQrcodeDesignId() bool {
	if o != nil && !IsNil(o.QrcodeDesignId) {
		return true
	}

	return false
}

// SetQrcodeDesignId gets a reference to the given string and assigns it to the QrcodeDesignId field.
func (o *CreateLinkRequest) SetQrcodeDesignId(v string) {
	o.QrcodeDesignId = &v
}

// GetQrcodeEnabled returns the QrcodeEnabled field value if set, zero value otherwise.
func (o *CreateLinkRequest) GetQrcodeEnabled() bool {
	if o == nil || IsNil(o.QrcodeEnabled) {
		var ret bool
		return ret
	}
	return *o.QrcodeEnabled
}

// GetQrcodeEnabledOk returns a tuple with the QrcodeEnabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateLinkRequest) GetQrcodeEnabledOk() (*bool, bool) {
	if o == nil || IsNil(o.QrcodeEnabled) {
		return nil, false
	}
	return o.QrcodeEnabled, true
}

// HasQrcodeEnabled returns a boolean if a field has been set.
func (o *CreateLinkRequest) HasQrcodeEnabled() bool {
	if o != nil && !IsNil(o.QrcodeEnabled) {
		return true
	}

	return false
}

// SetQrcodeEnabled gets a reference to the given bool and assigns it to the QrcodeEnabled field.
func (o *CreateLinkRequest) SetQrcodeEnabled(v bool) {
	o.QrcodeEnabled = &v
}

// GetQrcodeTemplateId returns the QrcodeTemplateId field value if set, zero value otherwise.
func (o *CreateLinkRequest) GetQrcodeTemplateId() string {
	if o == nil || IsNil(o.QrcodeTemplateId) {
		var ret string
		return ret
	}
	return *o.QrcodeTemplateId
}

// GetQrcodeTemplateIdOk returns a tuple with the QrcodeTemplateId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateLinkRequest) GetQrcodeTemplateIdOk() (*string, bool) {
	if o == nil || IsNil(o.QrcodeTemplateId) {
		return nil, false
	}
	return o.QrcodeTemplateId, true
}

// HasQrcodeTemplateId returns a boolean if a field has been set.
func (o *CreateLinkRequest) HasQrcodeTemplateId() bool {
	if o != nil && !IsNil(o.QrcodeTemplateId) {
		return true
	}

	return false
}

// SetQrcodeTemplateId gets a reference to the given string and assigns it to the QrcodeTemplateId field.
func (o *CreateLinkRequest) SetQrcodeTemplateId(v string) {
	o.QrcodeTemplateId = &v
}

// GetShortlink returns the Shortlink field value if set, zero value otherwise.
func (o *CreateLinkRequest) GetShortlink() string {
	if o == nil || IsNil(o.Shortlink) {
		var ret string
		return ret
	}
	return *o.Shortlink
}

// GetShortlinkOk returns a tuple with the Shortlink field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateLinkRequest) GetShortlinkOk() (*string, bool) {
	if o == nil || IsNil(o.Shortlink) {
		return nil, false
	}
	return o.Shortlink, true
}

// HasShortlink returns a boolean if a field has been set.
func (o *CreateLinkRequest) HasShortlink() bool {
	if o != nil && !IsNil(o.Shortlink) {
		return true
	}

	return false
}

// SetShortlink gets a reference to the given string and assigns it to the Shortlink field.
func (o *CreateLinkRequest) SetShortlink(v string) {
	o.Shortlink = &v
}

// GetTags returns the Tags field value if set, zero value otherwise.
func (o *CreateLinkRequest) GetTags() []string {
	if o == nil || IsNil(o.Tags) {
		var ret []string
		return ret
	}
	return o.Tags
}

// GetTagsOk returns a tuple with the Tags field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateLinkRequest) GetTagsOk() ([]string, bool) {
	if o == nil || IsNil(o.Tags) {
		return nil, false
	}
	return o.Tags, true
}

// HasTags returns a boolean if a field has been set.
func (o *CreateLinkRequest) HasTags() bool {
	if o != nil && !IsNil(o.Tags) {
		return true
	}

	return false
}

// SetTags gets a reference to the given []string and assigns it to the Tags field.
func (o *CreateLinkRequest) SetTags(v []string) {
	o.Tags = v
}

// GetWaitForQrcode returns the WaitForQrcode field value if set, zero value otherwise.
func (o *CreateLinkRequest) GetWaitForQrcode() bool {
	if o == nil || IsNil(o.WaitForQrcode) {
		var ret bool
		return ret
	}
	return *o.WaitForQrcode
}

// GetWaitForQrcodeOk returns a tuple with the WaitForQrcode field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateLinkRequest) GetWaitForQrcodeOk() (*bool, bool) {
	if o == nil || IsNil(o.WaitForQrcode) {
		return nil, false
	}
	return o.WaitForQrcode, true
}

// HasWaitForQrcode returns a boolean if a field has been set.
func (o *CreateLinkRequest) HasWaitForQrcode() bool {
	if o != nil && !IsNil(o.WaitForQrcode) {
		return true
	}

	return false
}

// SetWaitForQrcode gets a reference to the given bool and assigns it to the WaitForQrcode field.
func (o *CreateLinkRequest) SetWaitForQrcode(v bool) {
	o.WaitForQrcode = &v
}

func (o CreateLinkRequest) MarshalJSON() ([]byte, error) {
	toSerialize,err := o.ToMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o CreateLinkRequest) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.ConversionTracking) {
		toSerialize["conversionTracking"] = o.ConversionTracking
	}
	if !IsNil(o.CustomDomainId) {
		toSerialize["customDomainId"] = o.CustomDomainId
	}
	toSerialize["destination"] = o.Destination
	if !IsNil(o.DirectoryId) {
		toSerialize["directoryId"] = o.DirectoryId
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
	if !IsNil(o.Purpose) {
		toSerialize["purpose"] = o.Purpose
	}
	if !IsNil(o.QrcodeDesignId) {
		toSerialize["qrcodeDesignId"] = o.QrcodeDesignId
	}
	if !IsNil(o.QrcodeEnabled) {
		toSerialize["qrcodeEnabled"] = o.QrcodeEnabled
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
	if !IsNil(o.WaitForQrcode) {
		toSerialize["waitForQrcode"] = o.WaitForQrcode
	}
	return toSerialize, nil
}

func (o *CreateLinkRequest) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"destination",
	}

	allProperties := make(map[string]interface{})

	err = json.Unmarshal(data, &allProperties)

	if err != nil {
		return err;
	}

	for _, requiredProperty := range(requiredProperties) {
		if _, exists := allProperties[requiredProperty]; !exists {
			return fmt.Errorf("no value given for required property %v", requiredProperty)
		}
	}

	varCreateLinkRequest := _CreateLinkRequest{}

	decoder := json.NewDecoder(bytes.NewReader(data))
	err = decoder.Decode(&varCreateLinkRequest)

	if err != nil {
		return err
	}

	*o = CreateLinkRequest(varCreateLinkRequest)

	return err
}

type NullableCreateLinkRequest struct {
	value *CreateLinkRequest
	isSet bool
}

func (v NullableCreateLinkRequest) Get() *CreateLinkRequest {
	return v.value
}

func (v *NullableCreateLinkRequest) Set(val *CreateLinkRequest) {
	v.value = val
	v.isSet = true
}

func (v NullableCreateLinkRequest) IsSet() bool {
	return v.isSet
}

func (v *NullableCreateLinkRequest) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableCreateLinkRequest(val *CreateLinkRequest) *NullableCreateLinkRequest {
	return &NullableCreateLinkRequest{value: val, isSet: true}
}

func (v NullableCreateLinkRequest) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableCreateLinkRequest) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}


