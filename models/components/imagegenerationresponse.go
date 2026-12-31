package components

import (
	"github.com/melaralabs/melara-go/internal/utils"
)

type ImageGenerationResponseData struct {
	RevisedPrompt *string `json:"revised_prompt,omitzero"`
	// Base64-encoded image bytes. Present unless the request asked for `response_format: "url"` and `url` was issued.
	B64JSON *string `json:"b64_json,omitzero"`
	// Media type (MIME type) of the image, e.g. `image/png`, `image/jpeg`, `image/webp`, `image/svg+xml`. May be omitted if the format could not be determined.
	MediaType *string `json:"media_type,omitzero"`
	// Signed download URL for the image bytes, issued for `response_format: "url"` requests. Valid until `expires_at`. Absent when the response fell back to `b64_json`.
	URL *string `json:"url,omitzero"`
}

func (i ImageGenerationResponseData) MarshalJSON() ([]byte, error) {
	return utils.MarshalJSON(i, "", false)
}

func (i *ImageGenerationResponseData) UnmarshalJSON(data []byte) error {
	if err := utils.UnmarshalJSON(data, &i, "", false, nil); err != nil {
		return err
	}
	return nil
}

func (i *ImageGenerationResponseData) GetB64JSON() *string {
	if i == nil {
		return nil
	}
	return i.B64JSON
}

func (i *ImageGenerationResponseData) GetMediaType() *string {
	if i == nil {
		return nil
	}
	return i.MediaType
}

func (i *ImageGenerationResponseData) GetURL() *string {
	if i == nil {
		return nil
	}
	return i.URL
}

// ImageGenerationResponse - Image generation response
type ImageGenerationResponse struct {
	// Unix timestamp (seconds) when the image was generated
	Created int64 `json:"created"`
	// Generated images
	Data      []ImageGenerationResponseData `json:"data"`
	ExpiresAt *int64                        `json:"expires_at,omitzero"`
	// Token and cost usage for the image generation request, when available
	Usage *ImageGenerationUsage `json:"usage,omitzero"`
}

func (i ImageGenerationResponse) MarshalJSON() ([]byte, error) {
	return utils.MarshalJSON(i, "", false)
}

func (i *ImageGenerationResponse) UnmarshalJSON(data []byte) error {
	if err := utils.UnmarshalJSON(data, &i, "", false, nil); err != nil {
		return err
	}
	return nil
}

func (i *ImageGenerationResponse) GetCreated() int64 {
	if i == nil {
		return 0
	}
	return i.Created
}

func (i *ImageGenerationResponse) GetData() []ImageGenerationResponseData {
	if i == nil {
		return []ImageGenerationResponseData{}
	}
	return i.Data
}

func (i *ImageGenerationResponse) GetExpiresAt() *int64 {
	if i == nil {
		return nil
	}
	return i.ExpiresAt
}

func (i *ImageGenerationResponse) GetUsage() *ImageGenerationUsage {
	if i == nil {
		return nil
	}
	return i.Usage
}
