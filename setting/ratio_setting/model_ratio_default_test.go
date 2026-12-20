package ratio_setting

import (
	"testing"

	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUnpricedModelDefaultsToOneYuanInputFiveYuanOutput(t *testing.T) {
	oldSelfUse := operation_setting.SelfUseModeEnabled
	operation_setting.SelfUseModeEnabled = true
	t.Cleanup(func() { operation_setting.SelfUseModeEnabled = oldSelfUse })

	modelName := "pricing-default-test-model"
	ratio, ok, matched := GetModelRatio(modelName)
	require.True(t, ok)
	assert.Equal(t, modelName, matched)
	assert.InDelta(t, DefaultModelRatio, ratio, 1e-15)
	assert.InDelta(t, 1.0, ratio*2*6.7, 1e-9)
	assert.InDelta(t, 5.0, GetCompletionRatio(modelName), 1e-9)
	assert.InDelta(t, 5.0, ratio*2*6.7*GetCompletionRatio(modelName), 1e-9)
	assert.True(t, IsUnpricedModel(modelName))
}

func TestExplicitModelRatioKeepsExistingCompletionFallback(t *testing.T) {
	saved := ModelRatio2JSONString()
	t.Cleanup(func() { require.NoError(t, UpdateModelRatioByJSONString(saved)) })
	require.NoError(t, UpdateModelRatioByJSONString(`{"pricing-explicit-ratio":1.25}`))

	ratio, ok, _ := GetModelRatio("pricing-explicit-ratio")
	require.True(t, ok)
	assert.Equal(t, 1.25, ratio)
	assert.False(t, IsUnpricedModel("pricing-explicit-ratio"))
	// 已配置倍率的老流程不变：输出倍率仍按引擎硬编码规则解析。
	assert.Equal(t, 1.0, GetCompletionRatio("pricing-explicit-ratio"))
}

func TestUnpricedModelHonorsExplicitCompletionRatio(t *testing.T) {
	saved := CompletionRatio2JSONString()
	t.Cleanup(func() { require.NoError(t, UpdateCompletionRatioByJSONString(saved)) })
	require.NoError(t, UpdateCompletionRatioByJSONString(`{"pricing-explicit-completion":3}`))

	info := GetCompletionRatioInfo("pricing-explicit-completion")
	assert.Equal(t, 3.0, info.Ratio)
	assert.False(t, info.Locked)
}
