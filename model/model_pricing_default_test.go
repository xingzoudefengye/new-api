package model

import (
	"testing"

	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/stretchr/testify/assert"
)

func TestEffectiveModelPricingDefaultsForUnpricedModel(t *testing.T) {
	oldSelfUse := operation_setting.SelfUseModeEnabled
	operation_setting.SelfUseModeEnabled = true
	t.Cleanup(func() { operation_setting.SelfUseModeEnabled = oldSelfUse })

	effective := effectiveModelPricing(map[string]map[string]any{}, "pricing-default-snapshot-model")
	assert.InDelta(t, 0.07462686567164179, effective["ModelRatio"], 1e-15)
	assert.InDelta(t, 5.0, effective["CompletionRatio"], 1e-15)
}
