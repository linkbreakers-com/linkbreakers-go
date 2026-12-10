/*
Linkbreakers API

The Linkbreakers REST API: links, QR codes, workflows, visitors and analytics, as JSON over HTTPS. Send a workspace API token as `Authorization: Bearer <token>`.  ## Entry points  `GET https://api.linkbreakers.com/` and `GET https://api.linkbreakers.com/v1` answer without credentials with the API's name, version and links. This document is served at `https://api.linkbreakers.com/openapi.json`.  ## Rate limits  Every response describes where the caller stands in the IETF `RateLimit-Policy` and `RateLimit` header fields (draft-ietf-httpapi-ratelimit-headers), and in `RateLimit-Limit`, `RateLimit-Remaining`, `RateLimit-Reset` and `X-RateLimit-Limit`, `X-RateLimit-Remaining`, `X-RateLimit-Reset` (a Unix timestamp) for clients that read those. A request past the limit gets `429 Too Many Requests` with `Retry-After` in seconds.  - Workspace API token: 720 requests per 60 seconds, per token. - Dashboard session or OAuth token: 600 requests per 60 seconds, per token. - No credentials: 300 requests per 60 seconds, per client IP.  Each plan also includes a number of API calls per billing cycle. Past it, calls answer `429` with the code `MAX_PUBLIC_API_QUERIED_REACHED` until the cycle renews or the plan changes.  ## Pagination  Every list pages with opaque cursors (AIP-158). Pass `pageSize`, then send the `nextPageToken` of each response back as `pageToken` (or its alias `cursor`) to get the next page. An empty or absent `nextPageToken` means the list is complete. Each list operation describes this in `x-pagination`.  ## Batches and background jobs  `POST /v1/links/bulk` creates up to 250 links in one transactional request; `POST /v1/links/batch` takes the same links as a bare JSON array. `POST /v1/links/bulk/jobs` accepts the same batch and answers `202 Accepted` at once with a link job and a `Location` header; poll `GET /v1/links/jobs/{id}` until `status` is `LINK_JOB_STATUS_SUCCEEDED` (the created link ids are in `linksBulkCreate.linkIds`) or `LINK_JOB_STATUS_FAILED` (`error` says why, and nothing was created). Link jobs can be read for 24 hours after they finish.  ## Paused workspaces  A free workspace whose members have not verified any email address is paused 7 days after sign-up. Its calls then answer `403` with the code `WORKSPACE_UNVERIFIED` and change nothing; QR codes and links keep working for visitors. To lift the pause, ask the workspace owner to verify their email: `POST /v1/members/email-verification` sends the verification email again, and works while the workspace is paused. `unverifiedPauseAt` on the workspace says when the pause starts.  ## Versioning and deprecation  The version is in the path: every operation lives under `/v1`. Within a version, changes are additive only: new operations, new optional request fields, new response fields and new enum values. Clients should ignore fields and enum values they do not know. Anything that would break an existing client ships under a new path version instead.  An operation is retired in two steps. First it is deprecated: it keeps working, is flagged `deprecated: true` in this document, and every response carries a `Deprecation` header field (RFC 9745) with the time it was deprecated and a `Link` with `rel=\"deprecation\"` to the policy. Then, at least 180 days later, it may be removed; that date is announced in advance in a `Sunset` header field (RFC 8594) and as `x-sunset` on the operation. The full policy: https://linkbreakers.com/help/article/api-versioning-and-deprecation-policy  A renamed operation keeps answering its former path while clients still call it, until that path's sunset at the latest: a former path no client calls for 14 days is removed. Responses on a former path carry the same `Deprecation`, `Sunset` and `Link` header fields; this document lists only the current path, and the policy lists the former paths that still answer.  ## Idempotent retries  Every POST, PUT and PATCH accepts an optional `Idempotency-Key` header (draft-ietf-httpapi-idempotency-key-header). Send a new unique value, such as a UUID, with each logical request and reuse it only to retry that request. A retry with the same key and the same request returns the first response, marked `Idempotent-Replayed: true`, instead of running again. Keys are scoped to the token and kept for 24 hours. The same key with a different request is refused with `422`, and a retry while the first request is still running gets `409` with `Retry-After`. Server errors (5xx) and refusals such as 401, 403 and 429 are not stored, so retrying them runs the request again.  ## Identifying your client  Send a `Linkbreakers-Client` request header saying which client made the call: `<client>/<version> (<details>)`, for example `my-integration/1.2.0 (python 3.12; linux)`. The official SDKs, the CLI and the MCP bridge set it for you, as `sdk-python/2.3.1 (python 3.12.4; linux)` or `cli/1.4.0 (darwin arm64)`. It is optional and changes nothing about how a request is handled; it tells us which clients and versions are in use, so we know what can be retired and what to fix first. Keep the details short and free of personal data. Browsers may send it too: it is allowed by CORS.

API version: 1.207.0
*/

// Code generated by OpenAPI Generator (https://openapi-generator.tech); DO NOT EDIT.

package linkbreakers

import (
	"encoding/json"
	"bytes"
	"fmt"
)

// checks if the ShortenTextRequest type satisfies the MappedNullable interface at compile time
var _ MappedNullable = &ShortenTextRequest{}

// ShortenTextRequest A text whose links are to be shortened, and how.
type ShortenTextRequest struct {
	// The campaign the message belongs to. It is added to every new link as a tag and saved in its metadata, and an address shortened again in the same campaign reuses its link.
	Campaign *string `json:"campaign,omitempty"`
	// The custom domain of the workspace the short links use (UUID). Empty uses the workspace's default short domain.
	CustomDomainId *string `json:"customDomainId,omitempty"`
	// The person the message goes to: an email address, a phone number with its country code (+14155550123), or your own id for that person, up to 200 characters. Each address gets a link of its own for this person, and a click on it identifies the visitor as them: the value is always saved as the visitor's `recipient` attribute, and an email or a phone number also becomes the visitor's email or phone. Empty makes links shared by everyone.
	Recipient *string `json:"recipient,omitempty"`
	// Tags given to every new link. A tag that does not exist is created.
	Tags []string `json:"tags,omitempty"`
	// The message, as you are about to send it: plain text, Markdown or HTML, up to 100,000 characters. Addresses must start with `http://` or `https://`.
	Text string `json:"text"`
	// The workflow each new link gets, as the document `POST /v1/links/{linkId}/workflow-steps/export` returns. It must name the step the visit leads to in `entry`. Every redirect step sends the visitor to the address from the text. Cannot be combined with `workflowFromLinkId`.
	Workflow *WorkflowStepsDocument `json:"workflow,omitempty"`
	// A link of the workspace (UUID) whose workflow each new link copies: its steps, their settings and the connections between them, with every redirect sent to the address from the text. Cannot be combined with `workflow`.
	WorkflowFromLinkId *string `json:"workflowFromLinkId,omitempty"`
}

type _ShortenTextRequest ShortenTextRequest

// NewShortenTextRequest instantiates a new ShortenTextRequest object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewShortenTextRequest(text string) *ShortenTextRequest {
	this := ShortenTextRequest{}
	this.Text = text
	return &this
}

// NewShortenTextRequestWithDefaults instantiates a new ShortenTextRequest object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewShortenTextRequestWithDefaults() *ShortenTextRequest {
	this := ShortenTextRequest{}
	return &this
}

// GetCampaign returns the Campaign field value if set, zero value otherwise.
func (o *ShortenTextRequest) GetCampaign() string {
	if o == nil || IsNil(o.Campaign) {
		var ret string
		return ret
	}
	return *o.Campaign
}

// GetCampaignOk returns a tuple with the Campaign field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ShortenTextRequest) GetCampaignOk() (*string, bool) {
	if o == nil || IsNil(o.Campaign) {
		return nil, false
	}
	return o.Campaign, true
}

// HasCampaign returns a boolean if a field has been set.
func (o *ShortenTextRequest) HasCampaign() bool {
	if o != nil && !IsNil(o.Campaign) {
		return true
	}

	return false
}

// SetCampaign gets a reference to the given string and assigns it to the Campaign field.
func (o *ShortenTextRequest) SetCampaign(v string) {
	o.Campaign = &v
}

// GetCustomDomainId returns the CustomDomainId field value if set, zero value otherwise.
func (o *ShortenTextRequest) GetCustomDomainId() string {
	if o == nil || IsNil(o.CustomDomainId) {
		var ret string
		return ret
	}
	return *o.CustomDomainId
}

// GetCustomDomainIdOk returns a tuple with the CustomDomainId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ShortenTextRequest) GetCustomDomainIdOk() (*string, bool) {
	if o == nil || IsNil(o.CustomDomainId) {
		return nil, false
	}
	return o.CustomDomainId, true
}

// HasCustomDomainId returns a boolean if a field has been set.
func (o *ShortenTextRequest) HasCustomDomainId() bool {
	if o != nil && !IsNil(o.CustomDomainId) {
		return true
	}

	return false
}

// SetCustomDomainId gets a reference to the given string and assigns it to the CustomDomainId field.
func (o *ShortenTextRequest) SetCustomDomainId(v string) {
	o.CustomDomainId = &v
}

// GetRecipient returns the Recipient field value if set, zero value otherwise.
func (o *ShortenTextRequest) GetRecipient() string {
	if o == nil || IsNil(o.Recipient) {
		var ret string
		return ret
	}
	return *o.Recipient
}

// GetRecipientOk returns a tuple with the Recipient field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ShortenTextRequest) GetRecipientOk() (*string, bool) {
	if o == nil || IsNil(o.Recipient) {
		return nil, false
	}
	return o.Recipient, true
}

// HasRecipient returns a boolean if a field has been set.
func (o *ShortenTextRequest) HasRecipient() bool {
	if o != nil && !IsNil(o.Recipient) {
		return true
	}

	return false
}

// SetRecipient gets a reference to the given string and assigns it to the Recipient field.
func (o *ShortenTextRequest) SetRecipient(v string) {
	o.Recipient = &v
}

// GetTags returns the Tags field value if set, zero value otherwise.
func (o *ShortenTextRequest) GetTags() []string {
	if o == nil || IsNil(o.Tags) {
		var ret []string
		return ret
	}
	return o.Tags
}

// GetTagsOk returns a tuple with the Tags field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ShortenTextRequest) GetTagsOk() ([]string, bool) {
	if o == nil || IsNil(o.Tags) {
		return nil, false
	}
	return o.Tags, true
}

// HasTags returns a boolean if a field has been set.
func (o *ShortenTextRequest) HasTags() bool {
	if o != nil && !IsNil(o.Tags) {
		return true
	}

	return false
}

// SetTags gets a reference to the given []string and assigns it to the Tags field.
func (o *ShortenTextRequest) SetTags(v []string) {
	o.Tags = v
}

// GetText returns the Text field value
func (o *ShortenTextRequest) GetText() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Text
}

// GetTextOk returns a tuple with the Text field value
// and a boolean to check if the value has been set.
func (o *ShortenTextRequest) GetTextOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Text, true
}

// SetText sets field value
func (o *ShortenTextRequest) SetText(v string) {
	o.Text = v
}

// GetWorkflow returns the Workflow field value if set, zero value otherwise.
func (o *ShortenTextRequest) GetWorkflow() WorkflowStepsDocument {
	if o == nil || IsNil(o.Workflow) {
		var ret WorkflowStepsDocument
		return ret
	}
	return *o.Workflow
}

// GetWorkflowOk returns a tuple with the Workflow field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ShortenTextRequest) GetWorkflowOk() (*WorkflowStepsDocument, bool) {
	if o == nil || IsNil(o.Workflow) {
		return nil, false
	}
	return o.Workflow, true
}

// HasWorkflow returns a boolean if a field has been set.
func (o *ShortenTextRequest) HasWorkflow() bool {
	if o != nil && !IsNil(o.Workflow) {
		return true
	}

	return false
}

// SetWorkflow gets a reference to the given WorkflowStepsDocument and assigns it to the Workflow field.
func (o *ShortenTextRequest) SetWorkflow(v WorkflowStepsDocument) {
	o.Workflow = &v
}

// GetWorkflowFromLinkId returns the WorkflowFromLinkId field value if set, zero value otherwise.
func (o *ShortenTextRequest) GetWorkflowFromLinkId() string {
	if o == nil || IsNil(o.WorkflowFromLinkId) {
		var ret string
		return ret
	}
	return *o.WorkflowFromLinkId
}

// GetWorkflowFromLinkIdOk returns a tuple with the WorkflowFromLinkId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ShortenTextRequest) GetWorkflowFromLinkIdOk() (*string, bool) {
	if o == nil || IsNil(o.WorkflowFromLinkId) {
		return nil, false
	}
	return o.WorkflowFromLinkId, true
}

// HasWorkflowFromLinkId returns a boolean if a field has been set.
func (o *ShortenTextRequest) HasWorkflowFromLinkId() bool {
	if o != nil && !IsNil(o.WorkflowFromLinkId) {
		return true
	}

	return false
}

// SetWorkflowFromLinkId gets a reference to the given string and assigns it to the WorkflowFromLinkId field.
func (o *ShortenTextRequest) SetWorkflowFromLinkId(v string) {
	o.WorkflowFromLinkId = &v
}

func (o ShortenTextRequest) MarshalJSON() ([]byte, error) {
	toSerialize,err := o.ToMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o ShortenTextRequest) ToMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !IsNil(o.Campaign) {
		toSerialize["campaign"] = o.Campaign
	}
	if !IsNil(o.CustomDomainId) {
		toSerialize["customDomainId"] = o.CustomDomainId
	}
	if !IsNil(o.Recipient) {
		toSerialize["recipient"] = o.Recipient
	}
	if !IsNil(o.Tags) {
		toSerialize["tags"] = o.Tags
	}
	toSerialize["text"] = o.Text
	if !IsNil(o.Workflow) {
		toSerialize["workflow"] = o.Workflow
	}
	if !IsNil(o.WorkflowFromLinkId) {
		toSerialize["workflowFromLinkId"] = o.WorkflowFromLinkId
	}
	return toSerialize, nil
}

func (o *ShortenTextRequest) UnmarshalJSON(data []byte) (err error) {
	// This validates that all required properties are included in the JSON object
	// by unmarshalling the object into a generic map with string keys and checking
	// that every required field exists as a key in the generic map.
	requiredProperties := []string{
		"text",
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

	varShortenTextRequest := _ShortenTextRequest{}

	decoder := json.NewDecoder(bytes.NewReader(data))
	err = decoder.Decode(&varShortenTextRequest)

	if err != nil {
		return err
	}

	*o = ShortenTextRequest(varShortenTextRequest)

	return err
}

type NullableShortenTextRequest struct {
	value *ShortenTextRequest
	isSet bool
}

func (v NullableShortenTextRequest) Get() *ShortenTextRequest {
	return v.value
}

func (v *NullableShortenTextRequest) Set(val *ShortenTextRequest) {
	v.value = val
	v.isSet = true
}

func (v NullableShortenTextRequest) IsSet() bool {
	return v.isSet
}

func (v *NullableShortenTextRequest) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableShortenTextRequest(val *ShortenTextRequest) *NullableShortenTextRequest {
	return &NullableShortenTextRequest{value: val, isSet: true}
}

func (v NullableShortenTextRequest) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableShortenTextRequest) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}


