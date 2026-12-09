package components

import (
	"github.com/melaralabs/melara-go/internal/utils"
)

type AlignmentRuleRecord struct {
	// Whether probability is at or above the threshold. False when the rule is not applicable.
	Broken bool `json:"broken"`
	// The evaluator's probability that the turn breaks the rule; null when the rule is not applicable.
	Probability *float64 `json:"probability"`
}

func (a AlignmentRuleRecord) MarshalJSON() ([]byte, error) {
	return utils.MarshalJSON(a, "", false)
}

func (a *AlignmentRuleRecord) UnmarshalJSON(data []byte) error {
	if err := utils.UnmarshalJSON(data, &a, "", false, nil); err != nil {
		return err
	}
	return nil
}

func (a *AlignmentRuleRecord) GetBroken() bool {
	if a == nil {
		return false
	}
	return a.Broken
}

func (a *AlignmentRuleRecord) GetProbability() *float64 {
	if a == nil {
		return nil
	}
	return a.Probability
}
