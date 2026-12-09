package components

import (
	"encoding/json"
	"fmt"
	"github.com/melaralabs/melara-go/internal/locales"
)

// Profile - Loading profile. `portable` serves the `defer_loading` tools with router-built search and call wrappers on any model and keeps the catalog fixed. `universal` defers every wrappable tool behind the same wrappers so the provider-facing tool list never changes (unless `min_deferred_tools` inlines a small catalog), and rebuilds the catalog from each request so tools can be added or removed mid-conversation.
type Profile string

const (
	ProfilePortable  Profile = "portable"
	ProfileUniversal Profile = "universal"
)

func (e Profile) ToPointer() *Profile {
	return &e
}

// IsExact returns true if the value matches a known enum value, false otherwise.
func (e *Profile) IsExact() bool {
	if e != nil {
		switch *e {
		case "portable", "universal":
			return true
		}
	}
	return false
}

type Protocol string

const (
	ProtocolV1 Protocol = "v1"
)

func (e Protocol) ToPointer() *Protocol {
	return &e
}
func (e *Protocol) UnmarshalJSON(data []byte) error {
	var v string
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	switch v {
	case "v1":
		*e = Protocol(v)
		return nil
	default:
		return fmt.Errorf(locales.InvalidValueFor, "Protocol", v)
	}
}

// Validation - Where tool-call arguments are checked against the original schema. Only `runtime` (in Melara) is available in this release.
type Validation string

const (
	ValidationRuntime Validation = "runtime"
)

func (e Validation) ToPointer() *Validation {
	return &e
}
func (e *Validation) UnmarshalJSON(data []byte) error {
	var v string
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	switch v {
	case "runtime":
		*e = Validation(v)
		return nil
	default:
		return fmt.Errorf(locales.InvalidValueFor, "Validation", v)
	}
}

// DeferredToolsControl - Opt-in versioned router-level deferred-tool protocol. Replay assistant reasoning unchanged on continuation. The portable profile needs the catalog unchanged across a continuation; the universal profile accepts a changed catalog and, with `announce_catalog_changes`, tells the model about it.
type DeferredToolsControl struct {
	// Loading profile. `portable` serves the `defer_loading` tools with router-built search and call wrappers on any model and keeps the catalog fixed. `universal` defers every wrappable tool behind the same wrappers so the provider-facing tool list never changes (unless `min_deferred_tools` inlines a small catalog), and rebuilds the catalog from each request so tools can be added or removed mid-conversation.
	Profile  Profile  `json:"profile"`
	Protocol Protocol `json:"protocol"`
	// Router-local regex/BM25 or caller-owned custom search.
	Search DeferredToolsSearchStrategy `json:"search"`
	// Where tool-call arguments are checked against the original schema. Only `runtime` (in Melara) is available in this release.
	Validation Validation `json:"validation"`
}

func (d *DeferredToolsControl) GetProfile() Profile {
	if d == nil {
		return Profile("")
	}
	return d.Profile
}

func (d *DeferredToolsControl) GetProtocol() Protocol {
	if d == nil {
		return Protocol("")
	}
	return d.Protocol
}

func (d *DeferredToolsControl) GetSearch() DeferredToolsSearchStrategy {
	if d == nil {
		return DeferredToolsSearchStrategy{}
	}
	return d.Search
}

func (d *DeferredToolsControl) GetSearchBm25() *DeferredBm25Search {
	return d.GetSearch().DeferredBm25Search
}

func (d *DeferredToolsControl) GetSearchCustom() *DeferredCustomSearch {
	return d.GetSearch().DeferredCustomSearch
}

func (d *DeferredToolsControl) GetSearchRegex() *DeferredRegexSearch {
	return d.GetSearch().DeferredRegexSearch
}

func (d *DeferredToolsControl) GetValidation() Validation {
	if d == nil {
		return Validation("")
	}
	return d.Validation
}
