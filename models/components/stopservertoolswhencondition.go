package components

import (
	"encoding/json"
	"fmt"
	"github.com/melaralabs/melara-go/internal/locales"
	"github.com/melaralabs/melara-go/internal/utils"
)

type StopServerToolsWhenConditionType string

const (
	StopServerToolsWhenConditionTypeFinishReasonIs StopServerToolsWhenConditionType = "finish_reason_is"
	StopServerToolsWhenConditionTypeHasToolCall    StopServerToolsWhenConditionType = "has_tool_call"
	StopServerToolsWhenConditionTypeMaxCost        StopServerToolsWhenConditionType = "max_cost"
	StopServerToolsWhenConditionTypeMaxTokensUsed  StopServerToolsWhenConditionType = "max_tokens_used"
	StopServerToolsWhenConditionTypeStepCountIs    StopServerToolsWhenConditionType = "step_count_is"
)

// StopServerToolsWhenCondition - A single condition that, when met, halts the server-tool agent loop.
type StopServerToolsWhenCondition struct {
	StopServerToolsWhenStepCountIs    *StopServerToolsWhenStepCountIs    `queryParam:"inline" union:"member"`
	StopServerToolsWhenHasToolCall    *StopServerToolsWhenHasToolCall    `queryParam:"inline" union:"member"`
	StopServerToolsWhenMaxTokensUsed  *StopServerToolsWhenMaxTokensUsed  `queryParam:"inline" union:"member"`
	StopServerToolsWhenMaxCost        *StopServerToolsWhenMaxCost        `queryParam:"inline" union:"member"`
	StopServerToolsWhenFinishReasonIs *StopServerToolsWhenFinishReasonIs `queryParam:"inline" union:"member"`

	Type StopServerToolsWhenConditionType
}

func CreateStopServerToolsWhenConditionFinishReasonIs(finishReasonIs StopServerToolsWhenFinishReasonIs) StopServerToolsWhenCondition {
	typ := StopServerToolsWhenConditionTypeFinishReasonIs

	typStr := StopServerToolsWhenFinishReasonIsType(typ)
	finishReasonIs.Type = typStr

	return StopServerToolsWhenCondition{
		StopServerToolsWhenFinishReasonIs: &finishReasonIs,
		Type:                              typ,
	}
}

func CreateStopServerToolsWhenConditionHasToolCall(hasToolCall StopServerToolsWhenHasToolCall) StopServerToolsWhenCondition {
	typ := StopServerToolsWhenConditionTypeHasToolCall

	typStr := StopServerToolsWhenHasToolCallType(typ)
	hasToolCall.Type = typStr

	return StopServerToolsWhenCondition{
		StopServerToolsWhenHasToolCall: &hasToolCall,
		Type:                           typ,
	}
}

func CreateStopServerToolsWhenConditionMaxCost(maxCost StopServerToolsWhenMaxCost) StopServerToolsWhenCondition {
	typ := StopServerToolsWhenConditionTypeMaxCost

	typStr := StopServerToolsWhenMaxCostType(typ)
	maxCost.Type = typStr

	return StopServerToolsWhenCondition{
		StopServerToolsWhenMaxCost: &maxCost,
		Type:                       typ,
	}
}

func CreateStopServerToolsWhenConditionMaxTokensUsed(maxTokensUsed StopServerToolsWhenMaxTokensUsed) StopServerToolsWhenCondition {
	typ := StopServerToolsWhenConditionTypeMaxTokensUsed

	typStr := StopServerToolsWhenMaxTokensUsedType(typ)
	maxTokensUsed.Type = typStr

	return StopServerToolsWhenCondition{
		StopServerToolsWhenMaxTokensUsed: &maxTokensUsed,
		Type:                             typ,
	}
}

func CreateStopServerToolsWhenConditionStepCountIs(stepCountIs StopServerToolsWhenStepCountIs) StopServerToolsWhenCondition {
	typ := StopServerToolsWhenConditionTypeStepCountIs

	typStr := StopServerToolsWhenStepCountIsType(typ)
	stepCountIs.Type = typStr

	return StopServerToolsWhenCondition{
		StopServerToolsWhenStepCountIs: &stepCountIs,
		Type:                           typ,
	}
}

func (u *StopServerToolsWhenCondition) UnmarshalJSON(data []byte) (err error) {
	previous := *u
	*u = StopServerToolsWhenCondition{}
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
	case "finish_reason_is":
		stopServerToolsWhenFinishReasonIs := new(StopServerToolsWhenFinishReasonIs)
		if err := utils.UnmarshalJSON(data, &stopServerToolsWhenFinishReasonIs, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "Type == finish_reason_is", "StopServerToolsWhenFinishReasonIs", "StopServerToolsWhenCondition", err)
		}

		u.StopServerToolsWhenFinishReasonIs = stopServerToolsWhenFinishReasonIs
		u.Type = StopServerToolsWhenConditionTypeFinishReasonIs
		return nil
	case "has_tool_call":
		stopServerToolsWhenHasToolCall := new(StopServerToolsWhenHasToolCall)
		if err := utils.UnmarshalJSON(data, &stopServerToolsWhenHasToolCall, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "Type == has_tool_call", "StopServerToolsWhenHasToolCall", "StopServerToolsWhenCondition", err)
		}

		u.StopServerToolsWhenHasToolCall = stopServerToolsWhenHasToolCall
		u.Type = StopServerToolsWhenConditionTypeHasToolCall
		return nil
	case "max_cost":
		stopServerToolsWhenMaxCost := new(StopServerToolsWhenMaxCost)
		if err := utils.UnmarshalJSON(data, &stopServerToolsWhenMaxCost, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "Type == max_cost", "StopServerToolsWhenMaxCost", "StopServerToolsWhenCondition", err)
		}

		u.StopServerToolsWhenMaxCost = stopServerToolsWhenMaxCost
		u.Type = StopServerToolsWhenConditionTypeMaxCost
		return nil
	case "max_tokens_used":
		stopServerToolsWhenMaxTokensUsed := new(StopServerToolsWhenMaxTokensUsed)
		if err := utils.UnmarshalJSON(data, &stopServerToolsWhenMaxTokensUsed, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "Type == max_tokens_used", "StopServerToolsWhenMaxTokensUsed", "StopServerToolsWhenCondition", err)
		}

		u.StopServerToolsWhenMaxTokensUsed = stopServerToolsWhenMaxTokensUsed
		u.Type = StopServerToolsWhenConditionTypeMaxTokensUsed
		return nil
	case "step_count_is":
		stopServerToolsWhenStepCountIs := new(StopServerToolsWhenStepCountIs)
		if err := utils.UnmarshalJSON(data, &stopServerToolsWhenStepCountIs, "", true, nil); err != nil {
			return fmt.Errorf(locales.CouldNotUnmarshalIntoExpectedTypeWithin, string(data), "Type == step_count_is", "StopServerToolsWhenStepCountIs", "StopServerToolsWhenCondition", err)
		}

		u.StopServerToolsWhenStepCountIs = stopServerToolsWhenStepCountIs
		u.Type = StopServerToolsWhenConditionTypeStepCountIs
		return nil
	}

	return fmt.Errorf(locales.CouldNotUnmarshalIntoAnySupportedUnionTypesFor, string(data), "StopServerToolsWhenCondition")
}

func (u StopServerToolsWhenCondition) MarshalJSON() ([]byte, error) {
	if u.StopServerToolsWhenStepCountIs != nil {
		return utils.MarshalJSON(u.StopServerToolsWhenStepCountIs, "", true)
	}

	if u.StopServerToolsWhenHasToolCall != nil {
		return utils.MarshalJSON(u.StopServerToolsWhenHasToolCall, "", true)
	}

	if u.StopServerToolsWhenMaxTokensUsed != nil {
		return utils.MarshalJSON(u.StopServerToolsWhenMaxTokensUsed, "", true)
	}

	if u.StopServerToolsWhenMaxCost != nil {
		return utils.MarshalJSON(u.StopServerToolsWhenMaxCost, "", true)
	}

	if u.StopServerToolsWhenFinishReasonIs != nil {
		return utils.MarshalJSON(u.StopServerToolsWhenFinishReasonIs, "", true)
	}

	return nil, fmt.Errorf(locales.CouldNotMarshalUnionTypeAllFieldsAreNull, "StopServerToolsWhenCondition")
}
