package components

import (
	"github.com/melaralabs/melara-go/internal/utils"
)

type SpeechRequestOutputDelivery string

const (
	SpeechRequestOutputDeliveryStream SpeechRequestOutputDelivery = "stream"
	SpeechRequestOutputDeliveryURL    SpeechRequestOutputDelivery = "url"
)

func (e SpeechRequestOutputDelivery) ToPointer() *SpeechRequestOutputDelivery {
	return &e
}

// SpeechRequestResponseFormat - Audio output format
type SpeechRequestResponseFormat string

const (
	SpeechRequestResponseFormatMp3 SpeechRequestResponseFormat = "mp3"
	SpeechRequestResponseFormatPcm SpeechRequestResponseFormat = "pcm"
	SpeechRequestResponseFormatWav SpeechRequestResponseFormat = "wav"
)

func (e SpeechRequestResponseFormat) ToPointer() *SpeechRequestResponseFormat {
	return &e
}

// IsExact returns true if the value matches a known enum value, false otherwise.
func (e *SpeechRequestResponseFormat) IsExact() bool {
	if e != nil {
		switch *e {
		case "mp3", "pcm", "wav":
			return true
		}
	}
	return false
}

// SpeechRequest - Text-to-speech request input
type SpeechRequest struct {
	Guardrails []string `json:"guardrails,omitzero"`
	// Text to synthesize, or a list of turns for multi-speaker input. Each turn has its own text, voice, and instructions. Multi-speaker input is supported by Gemini TTS models, by Fish Audio models other than S1, and by Speechify dialogue models.
	Input SpeechInput `json:"input"`
	// Reference content for stateless voice cloning or voice design. Audio mode: one to three `input_audio` parts, each optionally paired with a `text` part carrying its transcript (a single clip accepts its transcript before or after it; with multiple clips each transcript immediately follows its clip), plus at most one `image_url` part as a scene image on providers that condition the cloned voice on its setting; only routed to endpoints that support voice cloning (and multiple references or image references when those parts are sent). Image mode: exactly one `image_url` part; only routed to endpoints that support image references. An empty array is treated as no reference.
	InputReferences []SpeechInputReference `json:"input_references,omitzero"`
	// Delivery instructions for the whole request, such as tone, pacing, or emotion. Supported by OpenAI gpt-4o-mini-tts, Gemini TTS, and Fish Audio models. Ignored by other providers.
	Instructions *string `json:"instructions,omitzero"`
	// TTS model identifier
	Model          string                       `json:"model"`
	OutputDelivery *SpeechRequestOutputDelivery `json:"output_delivery,omitzero"`
	// Audio output format
	ResponseFormat *SpeechRequestResponseFormat `default:"pcm" json:"response_format"`
	// A unique identifier for grouping related requests (e.g., a conversation or agent workflow). Used for observability grouping in Broadcast and private logging; never sent to the provider. If provided in both the request body and the x-session-id header, the body value takes precedence. Maximum of 256 characters.
	SessionID *string `json:"session_id,omitzero"`
	// Playback speed multiplier. Honored by models that support it (e.g. OpenAI TTS). Other providers either ignore it or return a 400 for a non-default value when the model has no speed control.
	Speed *float64 `json:"speed,omitzero"`
	// Metadata for observability and tracing. Known keys (trace_id, trace_name, span_name, generation_name, parent_span_id) have special handling. Additional keys are passed through as custom metadata to configured broadcast destinations.
	Trace *TraceConfig `json:"trace,omitzero"`
	// A unique identifier representing your end-user. Forwarded to Broadcast and private logging as the end-user id; never sent to the provider.
	User *string `json:"user,omitzero"`
	// Voice identifier (provider-specific). Required by most providers; only Seed Audio, HeyGen, Fish Audio, AssemblyAI, Speechify accept requests without it.
	Voice *string `json:"voice,omitzero"`
}

func (s SpeechRequest) MarshalJSON() ([]byte, error) {
	return utils.MarshalJSON(s, "", false)
}

func (s *SpeechRequest) UnmarshalJSON(data []byte) error {
	if err := utils.UnmarshalJSON(data, &s, "", false, nil); err != nil {
		return err
	}
	return nil
}

func (s *SpeechRequest) GetInput() SpeechInput {
	if s == nil {
		return SpeechInput{}
	}
	return s.Input
}

func (s *SpeechRequest) GetInputReferences() []SpeechInputReference {
	if s == nil {
		return nil
	}
	return s.InputReferences
}

func (s *SpeechRequest) GetInstructions() *string {
	if s == nil {
		return nil
	}
	return s.Instructions
}

func (s *SpeechRequest) GetModel() string {
	if s == nil {
		return ""
	}
	return s.Model
}

func (s *SpeechRequest) GetOutputDelivery() *SpeechRequestOutputDelivery {
	if s == nil {
		return nil
	}
	return s.OutputDelivery
}

func (s *SpeechRequest) GetResponseFormat() *SpeechRequestResponseFormat {
	if s == nil {
		return nil
	}
	return s.ResponseFormat
}

func (s *SpeechRequest) GetSessionID() *string {
	if s == nil {
		return nil
	}
	return s.SessionID
}

func (s *SpeechRequest) GetSpeed() *float64 {
	if s == nil {
		return nil
	}
	return s.Speed
}

func (s *SpeechRequest) GetTrace() *TraceConfig {
	if s == nil {
		return nil
	}
	return s.Trace
}

func (s *SpeechRequest) GetUser() *string {
	if s == nil {
		return nil
	}
	return s.User
}

func (s *SpeechRequest) GetVoice() *string {
	if s == nil {
		return nil
	}
	return s.Voice
}
