/*
Linkbreakers API

The Linkbreakers REST API: links, QR codes, workflows, visitors and analytics, as JSON over HTTPS. Send a workspace API token as `Authorization: Bearer <token>`.  ## Entry points  `GET https://api.linkbreakers.com/` and `GET https://api.linkbreakers.com/v1` answer without credentials with the API's name, version and links. This document is served at `https://api.linkbreakers.com/openapi.json`.  ## Rate limits  Every response describes where the caller stands in the IETF `RateLimit-Policy` and `RateLimit` header fields (draft-ietf-httpapi-ratelimit-headers), and in `RateLimit-Limit`, `RateLimit-Remaining`, `RateLimit-Reset` and `X-RateLimit-Limit`, `X-RateLimit-Remaining`, `X-RateLimit-Reset` (a Unix timestamp) for clients that read those. A request past the limit gets `429 Too Many Requests` with `Retry-After` in seconds.  - Workspace API token: 720 requests per 60 seconds, per token. - Dashboard session or OAuth token: 600 requests per 60 seconds, per token. - No credentials: 300 requests per 60 seconds, per client IP.  Each plan also includes a number of API calls per billing cycle. Past it, calls answer `429` with the code `MAX_PUBLIC_API_QUERIED_REACHED` until the cycle renews or the plan changes.  ## Pagination  Every list pages with opaque cursors (AIP-158). Pass `pageSize`, then send the `nextPageToken` of each response back as `pageToken` (or its alias `cursor`) to get the next page. An empty or absent `nextPageToken` means the list is complete. Each list operation describes this in `x-pagination`.  ## Batches and background jobs  `POST /v1/links/bulk` creates up to 250 links in one transactional request; `POST /v1/links/batch` takes the same links as a bare JSON array. `POST /v1/links/bulk/jobs` accepts the same batch and answers `202 Accepted` at once with a link job and a `Location` header; poll `GET /v1/links/jobs/{id}` until `status` is `LINK_JOB_STATUS_SUCCEEDED` (the created link ids are in `linksBulkCreate.linkIds`) or `LINK_JOB_STATUS_FAILED` (`error` says why, and nothing was created). Link jobs can be read for 24 hours after they finish.  ## Paused workspaces  A free workspace whose members have not verified any email address is paused 7 days after sign-up. Its calls then answer `403` with the code `WORKSPACE_UNVERIFIED` and change nothing; QR codes and links keep working for visitors. To lift the pause, ask the workspace owner to verify their email: `POST /v1/members/email-verification` sends the verification email again, and works while the workspace is paused. `unverifiedPauseAt` on the workspace says when the pause starts.  ## Versioning and deprecation  The version is in the path: every operation lives under `/v1`. Within a version, changes are additive only: new operations, new optional request fields, new response fields and new enum values. Clients should ignore fields and enum values they do not know. Anything that would break an existing client ships under a new path version instead.  An operation is retired in two steps. First it is deprecated: it keeps working, is flagged `deprecated: true` in this document, and every response carries a `Deprecation` header field (RFC 9745) with the time it was deprecated and a `Link` with `rel=\"deprecation\"` to the policy. Then, at least 180 days later, it may be removed; that date is announced in advance in a `Sunset` header field (RFC 8594) and as `x-sunset` on the operation. The full policy: https://linkbreakers.com/help/article/api-versioning-and-deprecation-policy  A renamed operation keeps answering its former path while clients still call it, until that path's sunset at the latest: a former path no client calls for 14 days is removed. Responses on a former path carry the same `Deprecation`, `Sunset` and `Link` header fields; this document lists only the current path, and the policy lists the former paths that still answer.  ## Idempotent retries  Every POST, PUT and PATCH accepts an optional `Idempotency-Key` header (draft-ietf-httpapi-idempotency-key-header). Send a new unique value, such as a UUID, with each logical request and reuse it only to retry that request. A retry with the same key and the same request returns the first response, marked `Idempotent-Replayed: true`, instead of running again. Keys are scoped to the token and kept for 24 hours. The same key with a different request is refused with `422`, and a retry while the first request is still running gets `409` with `Retry-After`. Server errors (5xx) and refusals such as 401, 403 and 429 are not stored, so retrying them runs the request again.  ## Identifying your client  Send a `Linkbreakers-Client` request header saying which client made the call: `<client>/<version> (<details>)`, for example `my-integration/1.2.0 (python 3.12; linux)`. The official SDKs, the CLI and the MCP bridge set it for you, as `sdk-python/2.3.1 (python 3.12.4; linux)` or `cli/1.4.0 (darwin arm64)`. It is optional and changes nothing about how a request is handled; it tells us which clients and versions are in use, so we know what can be retired and what to fix first. Keep the details short and free of personal data. Browsers may send it too: it is allowed by CORS.

API version: 1.206.0
*/

// Code generated by OpenAPI Generator (https://openapi-generator.tech); DO NOT EDIT.

package linkbreakers

import (
	"encoding/json"
)

// checks if the ShortenedTextLink type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &ShortenedTextLink{}

// ShortenedTextLink An address of the text and the short link that replaced it.
type ShortenedTextLink struct {
	// The link's ID (UUID).
	LinkId *string `json:"linkId,omitempty"`
	// The address as it was in the text.
	OriginalUrl *string `json:"originalUrl,omitempty"`
	// True when an existing link was reused rather than created.
	Reused *bool `json:"reused,omitempty"`
	// The short link now in its place.
	ShortUrl *string `json:"shortUrl,omitempty"`
}

// NewShortenedTextLink instantiates a new ShortenedTextLink object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewShortenedTextLink() *ShortenedTextLink {
	this := ShortenedTextLink{}
	return &this
}

// NewShortenedTextLinkWithDefaults instantiates a new ShortenedTextLink object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewShortenedTextLinkWithDefaults() *ShortenedTextLink {
	this := ShortenedTextLink{}
	return &this
}

// GetLinkId returns the LinkId field value if set, zero value otherwise.
func (o *ShortenedTextLink) GetLinkId() string {
	if o == nil || IsNil(o.LinkId) {
		var ret string
		return ret
	}
	return *o.LinkId
}

// GetLinkIdOk returns a tuple with the LinkId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ShortenedTextLink) GetLinkIdOk() (*string, bool) {
	if o == nil || IsNil(o.LinkId) {
		return nil, false
	}
	return o.LinkId, true
}

// HasLinkId returns a boolean if a field has been set.
func (o *ShortenedTextLink) HasLinkId() bool {
	if o != nil && !IsNil(o.LinkId) {
		return true
	}

	return false
}

// SetLinkId gets a reference to the given string and assigns it to the LinkId field.
func (o *ShortenedTextLink) SetLinkId(v string) {
	o.LinkId = &v
}

// GetOriginalUrl returns the OriginalUrl field value if set, zero value otherwise.
func (o *ShortenedTextLink) GetOriginalUrl() string {
	if o == nil || IsNil(o.OriginalUrl) {
		var ret string
		return ret
	}
	return *o.OriginalUrl
}

// GetOriginalUrlOk returns a tuple with the OriginalUrl field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ShortenedTextLink) GetOriginalUrlOk() (*string, bool) {
	if o == nil || IsNil(o.OriginalUrl) {
		return nil, false
	}
	return o.OriginalUrl, true
}

// HasOriginalUrl returns a boolean if a field has been set.
func (o *ShortenedTextLink) HasOriginalUrl() bool {
	if o != nil && !IsNil(o.OriginalUrl) {
		return true
	}

	return false
}

// SetOriginalUrl gets a reference to the given string and assigns it to the OriginalUrl field.
func (o *ShortenedTextLink) SetOriginalUrl(v string) {
	o.OriginalUrl = &v
}

// GetReused returns the Reused field value if set, zero value otherwise.
func (o *ShortenedTextLink) GetReused() bool {
	if o == nil || IsNil(o.Reused) {
		var ret bool
		return ret
	}
	return *o.Reused
}

// GetReusedOk returns a tuple with the Reused field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ShortenedTextLink) GetReusedOk() (*bool, bool) {
	if o == nil || IsNil(o.Reused) {
		return nil, false
	}
	return o.Reused, true
}

// HasReused returns a boolean if a field has been set.
func (o *ShortenedTextLink) HasReused() bool {
	if o != nil && !IsNil(o.Reused) {
		return true
	}

	return false
}

// SetReused gets a reference to the given bool and assigns it to the Reused field.
func (o *ShortenedTextLink) SetReused(v bool) {
	o.Reused = &v
}

// GetShortUrl returns the ShortUrl field value if set, zero value otherwise.
func (o *ShortenedTextLink) GetShortUrl() string {
	if o == nil || IsNil(o.ShortUrl) {
		var ret string
		return ret
	}
	return *o.ShortUrl
}

// GetShortUrlOk returns a tuple with the ShortUrl field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ShortenedTextLink) GetShortUrlOk() (*string, bool) {
	if o == nil || IsNil(o.ShortUrl) {
		return nil, false
	}
	return o.ShortUrl, true
}

// HasShortUrl returns a boolean if a field has been set.
func (o *ShortenedTextLink) HasShortUrl() bool {
	if o != nil && !IsNil(o.ShortUrl) {
		return true
	}

	return false
}

// SetShortUrl gets a reference to the given string and assigns it to the ShortUrl field.
func (o *ShortenedTextLink) SetShortUrl(v string) {
	o.ShortUrl = &v
}

func (o ShortenedTextLink) MarshalJSON() ([]byte, error) {
	toSerialize,err := o.ToMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o ShortenedTextLink) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.LinkId) {
		toSerialize["linkId"] = o.LinkId
	}
	if !IsNil(o.OriginalUrl) {
		toSerialize["originalUrl"] = o.OriginalUrl
	}
	if !IsNil(o.Reused) {
		toSerialize["reused"] = o.Reused
	}
	if !IsNil(o.ShortUrl) {
		toSerialize["shortUrl"] = o.ShortUrl
	}
	return toSerialize, nil
}

type NullableShortenedTextLink struct {
	value *ShortenedTextLink
	isSet bool
}

func (v NullableShortenedTextLink) Get() *ShortenedTextLink {
	return v.value
}

func (v *NullableShortenedTextLink) Set(val *ShortenedTextLink) {
	v.value = val
	v.isSet = true
}

func (v NullableShortenedTextLink) IsSet() bool {
	return v.isSet
}

func (v *NullableShortenedTextLink) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableShortenedTextLink(val *ShortenedTextLink) *NullableShortenedTextLink {
	return &NullableShortenedTextLink{value: val, isSet: true}
}

func (v NullableShortenedTextLink) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableShortenedTextLink) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}


