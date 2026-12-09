package components

import (
	"encoding/json"
	"fmt"
	"github.com/melaralabs/melara-go/internal/locales"
	"github.com/melaralabs/melara-go/internal/utils"
)

type DeferredToolsSearchStrategyType string

const (
	DeferredToolsSearchStrategyTypeBm25   DeferredToolsSearchStrategyType = "bm25"
	DeferredToolsSearchStrategyTypeCustom DeferredToolsSearchStrategyType = "custom"
	DeferredToolsSearchStrategyTypeRegex  DeferredToolsSearchStrategyType = "regex"
)

// DeferredToolsSearchStrategy - Router-local regex/BM25 or caller-owned custom search.
type DeferredToolsSearchStrategy struct {
	DeferredRegexSearch  *DeferredRegexSearch  `queryParam:"inline" union:"member"`
	DeferredBm25Search   *DeferredBm25Search   `queryParam:"inline" union:"member"`
	DeferredCustomSearch *DeferredCustomSearch `queryParam:"inline" union:"member"`

	Type DeferredToolsSearchStrategyType
}

func CreateDeferredToolsSearchStrategyBm25(bm25 DeferredBm25Search) DeferredToolsSearchStrategy {
	typ := DeferredToolsSearchStrategyTypeBm25

	typStr := DeferredBm25SearchType(typ)
	bm25.Type = typStr

	return DeferredToolsSearchStrategy{
		DeferredBm25Search: &bm25,
		Type:               typ,
	}
}

func CreateDeferredToolsSearchStrategyCustom(custom DeferredCustomSearch) DeferredToolsSearchStrategy {
	typ := DeferredToolsSearchStrategyTypeCustom

	typStr := DeferredCustomSearchType(typ)
	custom.Type = typStr

	return DeferredToolsSearchStrategy{
		DeferredCustomSearch: &custom,
		Type:                 typ,
	}
}

func CreateDeferredToolsSearchStrategyRegex(regex DeferredRegexSearch) DeferredToolsSearchStrategy {
	typ := DeferredToolsSearchStrategyTypeRegex

	typStr := DeferredRegexSearchType(typ)
	regex.Type = typStr

	return DeferredToolsSearchStrategy{
		DeferredRegexSearch: &regex,
		Type:                typ,
	}
}

func (u *DeferredToolsSearchStrategy) UnmarshalJSON(data []byte) (err error) {
	previous := *u
	*u = DeferredToolsSearchStrategy{}
	defer func() {
		if err != nil {
			*u = previous
		}
	}()

	type discriminator struct {
		Type string `json:"type"`
	}

	dis := new(discriminator)
	if err := json.Unmarshal(data, &dis); err != nil {
		return fmt.Errorf(locales.CouldNotUnmarshalDiscriminator, err)
	}

	switch dis.Type {
	case "bm25":
		deferredBm25Search := new(DeferredBm25Search)
		if err := utils.UnmarshalJSON(data, &deferredBm25Search, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "Type == bm25", "DeferredBm25Search", "DeferredToolsSearchStrategy", err)
		}

		u.DeferredBm25Search = deferredBm25Search
		u.Type = DeferredToolsSearchStrategyTypeBm25
		return nil
	case "custom":
		deferredCustomSearch := new(DeferredCustomSearch)
		if err := utils.UnmarshalJSON(data, &deferredCustomSearch, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "Type == custom", "DeferredCustomSearch", "DeferredToolsSearchStrategy", err)
		}

		u.DeferredCustomSearch = deferredCustomSearch
		u.Type = DeferredToolsSearchStrategyTypeCustom
		return nil
	case "regex":
		deferredRegexSearch := new(DeferredRegexSearch)
		if err := utils.UnmarshalJSON(data, &deferredRegexSearch, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "Type == regex", "DeferredRegexSearch", "DeferredToolsSearchStrategy", err)
		}

		u.DeferredRegexSearch = deferredRegexSearch
		u.Type = DeferredToolsSearchStrategyTypeRegex
		return nil
	}

	return fmt.Errorf(locales.CouldNotUnmarshalIntoAnySupportedUnionTypesFor, string(data), "DeferredToolsSearchStrategy")
}

func (u DeferredToolsSearchStrategy) MarshalJSON() ([]byte, error) {
	if u.DeferredRegexSearch != nil {
		return utils.MarshalJSON(u.DeferredRegexSearch, "", true)
	}

	if u.DeferredBm25Search != nil {
		return utils.MarshalJSON(u.DeferredBm25Search, "", true)
	}

	if u.DeferredCustomSearch != nil {
		return utils.MarshalJSON(u.DeferredCustomSearch, "", true)
	}

	return nil, fmt.Errorf(locales.CouldNotMarshalUnionTypeAllFieldsAreNull, "DeferredToolsSearchStrategy")
}
