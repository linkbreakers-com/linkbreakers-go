/*
Linkbreakers API

The Linkbreakers REST API: links, QR codes, workflows, visitors and analytics, as JSON over HTTPS. Send a workspace API token as `Authorization: Bearer <token>`.  ## Entry points  `GET https://api.linkbreakers.com/` and `GET https://api.linkbreakers.com/v1` answer without credentials with the API's name, version and links. This document is served at `https://api.linkbreakers.com/openapi.json`.  ## Rate limits  Every response describes where the caller stands in the IETF `RateLimit-Policy` and `RateLimit` header fields (draft-ietf-httpapi-ratelimit-headers), and in `RateLimit-Limit`, `RateLimit-Remaining`, `RateLimit-Reset` and `X-RateLimit-Limit`, `X-RateLimit-Remaining`, `X-RateLimit-Reset` (a Unix timestamp) for clients that read those. A request past the limit gets `429 Too Many Requests` with `Retry-After` in seconds.  - Workspace API token: 720 requests per 60 seconds, per token. - Dashboard session or OAuth token: 600 requests per 60 seconds, per token. - No credentials: 300 requests per 60 seconds, per client IP.  Each plan also includes a number of API calls per billing cycle. Past it, calls answer `429` with the code `MAX_PUBLIC_API_QUERIED_REACHED` until the cycle renews or the plan changes.  ## Pagination  Every list pages with opaque cursors (AIP-158). Pass `pageSize`, then send the `nextPageToken` of each response back as `pageToken` (or its alias `cursor`) to get the next page. An empty or absent `nextPageToken` means the list is complete. Each list operation describes this in `x-pagination`.  ## Batches and background jobs  `POST /v1/links/bulk` creates up to 250 links in one transactional request; `POST /v1/links/batch` takes the same links as a bare JSON array. `POST /v1/links/bulk/jobs` accepts the same batch and answers `202 Accepted` at once with a link job and a `Location` header; poll `GET /v1/links/jobs/{id}` until `status` is `LINK_JOB_STATUS_SUCCEEDED` (the created link ids are in `linksBulkCreate.linkIds`) or `LINK_JOB_STATUS_FAILED` (`error` says why, and nothing was created). Link jobs can be read for 24 hours after they finish.  ## Paused workspaces  A free workspace whose members have not verified any email address is paused 7 days after sign-up. Its calls then answer `403` with the code `WORKSPACE_UNVERIFIED` and change nothing; QR codes and links keep working for visitors. To lift the pause, ask the workspace owner to verify their email: `POST /v1/members/email-verification` sends the verification email again, and works while the workspace is paused. `unverifiedPauseAt` on the workspace says when the pause starts.  ## Versioning and deprecation  The version is in the path: every operation lives under `/v1`. Within a version, changes are additive only: new operations, new optional request fields, new response fields and new enum values. Clients should ignore fields and enum values they do not know. Anything that would break an existing client ships under a new path version instead.  An operation is retired in two steps. First it is deprecated: it keeps working, is flagged `deprecated: true` in this document, and every response carries a `Deprecation` header field (RFC 9745) with the time it was deprecated and a `Link` with `rel=\"deprecation\"` to the policy. Then, at least 180 days later, it may be removed; that date is announced in advance in a `Sunset` header field (RFC 8594) and as `x-sunset` on the operation. The full policy: https://linkbreakers.com/help/article/api-versioning-and-deprecation-policy  A renamed operation keeps answering its former path while clients still call it, until that path's sunset at the latest: a former path no client calls for 14 days is removed. Responses on a former path carry the same `Deprecation`, `Sunset` and `Link` header fields; this document lists only the current path, and the policy lists the former paths that still answer.  ## Idempotent retries  Every POST, PUT and PATCH accepts an optional `Idempotency-Key` header (draft-ietf-httpapi-idempotency-key-header). Send a new unique value, such as a UUID, with each logical request and reuse it only to retry that request. A retry with the same key and the same request returns the first response, marked `Idempotent-Replayed: true`, instead of running again. Keys are scoped to the token and kept for 24 hours. The same key with a different request is refused with `422`, and a retry while the first request is still running gets `409` with `Retry-After`. Server errors (5xx) and refusals such as 401, 403 and 429 are not stored, so retrying them runs the request again.  ## Identifying your client  Send a `Linkbreakers-Client` request header saying which client made the call: `<client>/<version> (<details>)`, for example `my-integration/1.2.0 (python 3.12; linux)`. The official SDKs, the CLI and the MCP bridge set it for you, as `sdk-python/2.3.1 (python 3.12.4; linux)` or `cli/1.4.0 (darwin arm64)`. It is optional and changes nothing about how a request is handled; it tells us which clients and versions are in use, so we know what can be retired and what to fix first. Keep the details short and free of personal data. Browsers may send it too: it is allowed by CORS.

API version: 1.207.0
*/

// Code generated by OpenAPI Generator (https://openapi-generator.tech); DO NOT EDIT.

package linkbreakers

import (
	"encoding/json"
)

// checks if the ContactSyncOptions type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &ContactSyncOptions{}

// ContactSyncOptions How contacts are made in a tool.
type ContactSyncOptions struct {
	// The visitor attribute key whose answer is the visitor's marketing consent, e.g. a form checkbox. A new connection reads the Linkbreakers consent, \"$marketingConsent\" (a Consent form field or the chat bot): a visitor without it is treated as one who did not consent. Empty: nobody is subscribed to marketing by Linkbreakers. Answers read as yes: granted, true, yes, 1, on, accepted, agree, oui, si, ja. In Freshsales a contact created without consent is not subscribed and a consent subscribes one not subscribed. Pipedrive has no subscription Linkbreakers sets: there the answer only decides, with listRequiresConsent, who gets the person label.
	ConsentAttributeKey *string `json:"consentAttributeKey,omitempty"`
	// Where the tool can, subscribe a consenting visitor through its double opt-in (a confirmation email) rather than directly. Constant Contact applies the account's own Confirmed Opt-in setting instead.
	DoubleOptIn *bool `json:"doubleOptIn,omitempty"`
	// Answers sent to fields named differently in the tool. Answers whose key is a field of the tool still go there without a mapping.
	FieldMappings []ContactFieldMapping `json:"fieldMappings,omitempty"`
	// Add contacts to the list only when they consented. Mailchimp keeps every contact in an audience, so there a visitor who did not consent is not synced at all. Klaviyo mails a list's members who never subscribed, so there the list always waits for consent: a visitor who did not consent is created as a profile outside the list.
	ListRequiresConsent *bool `json:"listRequiresConsent,omitempty"`
	// For a deal: the pipeline, as listed by the CRM's pipelines.
	PipelineId *string `json:"pipelineId,omitempty"`
	// For a CRM: what is created with each contact.
	RecordKind *ContactRecordKind `json:"recordKind,omitempty"`
	// For a lead or deal: its title. \"{link}\" stands for the link's name and \"{name}\" for the visitor's name or email.
	RecordTitle *string `json:"recordTitle,omitempty"`
	// For a deal: the stage in that pipeline.
	StageId *string `json:"stageId,omitempty"`
	// Tags added to each contact, where the tool has tags. \"{link}\" stands for the name of the link the visitor came through.
	Tags []string `json:"tags,omitempty"`
}

// NewContactSyncOptions instantiates a new ContactSyncOptions object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewContactSyncOptions() *ContactSyncOptions {
	this := ContactSyncOptions{}
	return &this
}

// NewContactSyncOptionsWithDefaults instantiates a new ContactSyncOptions object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewContactSyncOptionsWithDefaults() *ContactSyncOptions {
	this := ContactSyncOptions{}
	return &this
}

// GetConsentAttributeKey returns the ConsentAttributeKey field value if set, zero value otherwise.
func (o *ContactSyncOptions) GetConsentAttributeKey() string {
	if o == nil || IsNil(o.ConsentAttributeKey) {
		var ret string
		return ret
	}
	return *o.ConsentAttributeKey
}

// GetConsentAttributeKeyOk returns a tuple with the ConsentAttributeKey field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ContactSyncOptions) GetConsentAttributeKeyOk() (*string, bool) {
	if o == nil || IsNil(o.ConsentAttributeKey) {
		return nil, false
	}
	return o.ConsentAttributeKey, true
}

// HasConsentAttributeKey returns a boolean if a field has been set.
func (o *ContactSyncOptions) HasConsentAttributeKey() bool {
	if o != nil && !IsNil(o.ConsentAttributeKey) {
		return true
	}

	return false
}

// SetConsentAttributeKey gets a reference to the given string and assigns it to the ConsentAttributeKey field.
func (o *ContactSyncOptions) SetConsentAttributeKey(v string) {
	o.ConsentAttributeKey = &v
}

// GetDoubleOptIn returns the DoubleOptIn field value if set, zero value otherwise.
func (o *ContactSyncOptions) GetDoubleOptIn() bool {
	if o == nil || IsNil(o.DoubleOptIn) {
		var ret bool
		return ret
	}
	return *o.DoubleOptIn
}

// GetDoubleOptInOk returns a tuple with the DoubleOptIn field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ContactSyncOptions) GetDoubleOptInOk() (*bool, bool) {
	if o == nil || IsNil(o.DoubleOptIn) {
		return nil, false
	}
	return o.DoubleOptIn, true
}

// HasDoubleOptIn returns a boolean if a field has been set.
func (o *ContactSyncOptions) HasDoubleOptIn() bool {
	if o != nil && !IsNil(o.DoubleOptIn) {
		return true
	}

	return false
}

// SetDoubleOptIn gets a reference to the given bool and assigns it to the DoubleOptIn field.
func (o *ContactSyncOptions) SetDoubleOptIn(v bool) {
	o.DoubleOptIn = &v
}

// GetFieldMappings returns the FieldMappings field value if set, zero value otherwise.
func (o *ContactSyncOptions) GetFieldMappings() []ContactFieldMapping {
	if o == nil || IsNil(o.FieldMappings) {
		var ret []ContactFieldMapping
		return ret
	}
	return o.FieldMappings
}

// GetFieldMappingsOk returns a tuple with the FieldMappings field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ContactSyncOptions) GetFieldMappingsOk() ([]ContactFieldMapping, bool) {
	if o == nil || IsNil(o.FieldMappings) {
		return nil, false
	}
	return o.FieldMappings, true
}

// HasFieldMappings returns a boolean if a field has been set.
func (o *ContactSyncOptions) HasFieldMappings() bool {
	if o != nil && !IsNil(o.FieldMappings) {
		return true
	}

	return false
}

// SetFieldMappings gets a reference to the given []ContactFieldMapping and assigns it to the FieldMappings field.
func (o *ContactSyncOptions) SetFieldMappings(v []ContactFieldMapping) {
	o.FieldMappings = v
}

// GetListRequiresConsent returns the ListRequiresConsent field value if set, zero value otherwise.
func (o *ContactSyncOptions) GetListRequiresConsent() bool {
	if o == nil || IsNil(o.ListRequiresConsent) {
		var ret bool
		return ret
	}
	return *o.ListRequiresConsent
}

// GetListRequiresConsentOk returns a tuple with the ListRequiresConsent field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ContactSyncOptions) GetListRequiresConsentOk() (*bool, bool) {
	if o == nil || IsNil(o.ListRequiresConsent) {
		return nil, false
	}
	return o.ListRequiresConsent, true
}

// HasListRequiresConsent returns a boolean if a field has been set.
func (o *ContactSyncOptions) HasListRequiresConsent() bool {
	if o != nil && !IsNil(o.ListRequiresConsent) {
		return true
	}

	return false
}

// SetListRequiresConsent gets a reference to the given bool and assigns it to the ListRequiresConsent field.
func (o *ContactSyncOptions) SetListRequiresConsent(v bool) {
	o.ListRequiresConsent = &v
}

// GetPipelineId returns the PipelineId field value if set, zero value otherwise.
func (o *ContactSyncOptions) GetPipelineId() string {
	if o == nil || IsNil(o.PipelineId) {
		var ret string
		return ret
	}
	return *o.PipelineId
}

// GetPipelineIdOk returns a tuple with the PipelineId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ContactSyncOptions) GetPipelineIdOk() (*string, bool) {
	if o == nil || IsNil(o.PipelineId) {
		return nil, false
	}
	return o.PipelineId, true
}

// HasPipelineId returns a boolean if a field has been set.
func (o *ContactSyncOptions) HasPipelineId() bool {
	if o != nil && !IsNil(o.PipelineId) {
		return true
	}

	return false
}

// SetPipelineId gets a reference to the given string and assigns it to the PipelineId field.
func (o *ContactSyncOptions) SetPipelineId(v string) {
	o.PipelineId = &v
}

// GetRecordKind returns the RecordKind field value if set, zero value otherwise.
func (o *ContactSyncOptions) GetRecordKind() ContactRecordKind {
	if o == nil || IsNil(o.RecordKind) {
		var ret ContactRecordKind
		return ret
	}
	return *o.RecordKind
}

// GetRecordKindOk returns a tuple with the RecordKind field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ContactSyncOptions) GetRecordKindOk() (*ContactRecordKind, bool) {
	if o == nil || IsNil(o.RecordKind) {
		return nil, false
	}
	return o.RecordKind, true
}

// HasRecordKind returns a boolean if a field has been set.
func (o *ContactSyncOptions) HasRecordKind() bool {
	if o != nil && !IsNil(o.RecordKind) {
		return true
	}

	return false
}

// SetRecordKind gets a reference to the given ContactRecordKind and assigns it to the RecordKind field.
func (o *ContactSyncOptions) SetRecordKind(v ContactRecordKind) {
	o.RecordKind = &v
}

// GetRecordTitle returns the RecordTitle field value if set, zero value otherwise.
func (o *ContactSyncOptions) GetRecordTitle() string {
	if o == nil || IsNil(o.RecordTitle) {
		var ret string
		return ret
	}
	return *o.RecordTitle
}

// GetRecordTitleOk returns a tuple with the RecordTitle field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ContactSyncOptions) GetRecordTitleOk() (*string, bool) {
	if o == nil || IsNil(o.RecordTitle) {
		return nil, false
	}
	return o.RecordTitle, true
}

// HasRecordTitle returns a boolean if a field has been set.
func (o *ContactSyncOptions) HasRecordTitle() bool {
	if o != nil && !IsNil(o.RecordTitle) {
		return true
	}

	return false
}

// SetRecordTitle gets a reference to the given string and assigns it to the RecordTitle field.
func (o *ContactSyncOptions) SetRecordTitle(v string) {
	o.RecordTitle = &v
}

// GetStageId returns the StageId field value if set, zero value otherwise.
func (o *ContactSyncOptions) GetStageId() string {
	if o == nil || IsNil(o.StageId) {
		var ret string
		return ret
	}
	return *o.StageId
}

// GetStageIdOk returns a tuple with the StageId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ContactSyncOptions) GetStageIdOk() (*string, bool) {
	if o == nil || IsNil(o.StageId) {
		return nil, false
	}
	return o.StageId, true
}

// HasStageId returns a boolean if a field has been set.
func (o *ContactSyncOptions) HasStageId() bool {
	if o != nil && !IsNil(o.StageId) {
		return true
	}

	return false
}

// SetStageId gets a reference to the given string and assigns it to the StageId field.
func (o *ContactSyncOptions) SetStageId(v string) {
	o.StageId = &v
}

// GetTags returns the Tags field value if set, zero value otherwise.
func (o *ContactSyncOptions) GetTags() []string {
	if o == nil || IsNil(o.Tags) {
		var ret []string
		return ret
	}
	return o.Tags
}

// GetTagsOk returns a tuple with the Tags field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ContactSyncOptions) GetTagsOk() ([]string, bool) {
	if o == nil || IsNil(o.Tags) {
		return nil, false
	}
	return o.Tags, true
}

// HasTags returns a boolean if a field has been set.
func (o *ContactSyncOptions) HasTags() bool {
	if o != nil && !IsNil(o.Tags) {
		return true
	}

	return false
}

// SetTags gets a reference to the given []string and assigns it to the Tags field.
func (o *ContactSyncOptions) SetTags(v []string) {
	o.Tags = v
}

func (o ContactSyncOptions) MarshalJSON() ([]byte, error) {
	toSerialize,err := o.ToMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o ContactSyncOptions) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.ConsentAttributeKey) {
		toSerialize["consentAttributeKey"] = o.ConsentAttributeKey
	}
	if !IsNil(o.DoubleOptIn) {
		toSerialize["doubleOptIn"] = o.DoubleOptIn
	}
	if !IsNil(o.FieldMappings) {
		toSerialize["fieldMappings"] = o.FieldMappings
	}
	if !IsNil(o.ListRequiresConsent) {
		toSerialize["listRequiresConsent"] = o.ListRequiresConsent
	}
	if !IsNil(o.PipelineId) {
		toSerialize["pipelineId"] = o.PipelineId
	}
	if !IsNil(o.RecordKind) {
		toSerialize["recordKind"] = o.RecordKind
	}
	if !IsNil(o.RecordTitle) {
		toSerialize["recordTitle"] = o.RecordTitle
	}
	if !IsNil(o.StageId) {
		toSerialize["stageId"] = o.StageId
	}
	if !IsNil(o.Tags) {
		toSerialize["tags"] = o.Tags
	}
	return toSerialize, nil
}

type NullableContactSyncOptions struct {
	value *ContactSyncOptions
	isSet bool
}

func (v NullableContactSyncOptions) Get() *ContactSyncOptions {
	return v.value
}

func (v *NullableContactSyncOptions) Set(val *ContactSyncOptions) {
	v.value = val
	v.isSet = true
}

func (v NullableContactSyncOptions) IsSet() bool {
	return v.isSet
}

func (v *NullableContactSyncOptions) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableContactSyncOptions(val *ContactSyncOptions) *NullableContactSyncOptions {
	return &NullableContactSyncOptions{value: val, isSet: true}
}

func (v NullableContactSyncOptions) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableContactSyncOptions) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}


