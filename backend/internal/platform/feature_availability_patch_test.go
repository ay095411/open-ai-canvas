package platform

import (
	"encoding/json"
	"testing"
)

func TestFeatureAvailabilityPatchStrictJSON(t *testing.T) {
	for _, raw := range []string{
		`null`, `[]`, `true`, `{}`, `{"unknown":true}`, `{"ecommerceEnabled":null}`,
		`{"ecommerceEnabled":"true"}`, `{"ecommerceEnabled":1}`, `{"ecommerceEnabled":{}}`,
		`{"ecommerceEnabled":true,"ecommerceEnabled":false}`, `{"ecommerceEnabled":true} {}`,
	} {
		t.Run(raw, func(t *testing.T) {
			var patch FeatureAvailabilityPatch
			if err := json.Unmarshal([]byte(raw), &patch); err == nil {
				t.Fatalf("invalid patch accepted: %s", raw)
			}
		})
	}
}

func TestFeatureAvailabilityPatchCoversEverySwitch(t *testing.T) {
	encoded, err := json.Marshal(FeatureAvailability{})
	if err != nil {
		t.Fatal(err)
	}
	// homeHallMode 是唯一的字符串字段，布尔开关由下面的遍历覆盖。
	var fields map[string]any
	if err := json.Unmarshal(encoded, &fields); err != nil {
		t.Fatal(err)
	}
	for key := range fields {
		if _, isSwitch := fields[key].(bool); !isSwitch {
			continue
		}
		t.Run(key, func(t *testing.T) {
			encoded, err := json.Marshal(map[string]bool{key: true})
			if err != nil {
				t.Fatal(err)
			}
			var patch FeatureAvailabilityPatch
			if err := json.Unmarshal(encoded, &patch); err != nil {
				t.Fatal(err)
			}
			result, err := patch.apply(FeatureAvailability{})
			if err != nil {
				t.Fatal(err)
			}
			encoded, err = json.Marshal(result)
			if err != nil {
				t.Fatal(err)
			}
			var actual map[string]any
			if err := json.Unmarshal(encoded, &actual); err != nil {
				t.Fatal(err)
			}
			for field, raw := range actual {
				enabled, isSwitch := raw.(bool)
				if !isSwitch {
					continue
				}
				if enabled != (field == key) {
					t.Fatalf("patch %s unexpectedly changed %s to %v", key, field, enabled)
				}
			}
		})
	}
}

func TestFeatureAvailabilityPatchHomeHallMode(t *testing.T) {
	before := DefaultFeatureAvailability()
	for _, raw := range []string{
		`{"homeHallMode":null}`,
		`{"homeHallMode":true}`,
		`{"homeHallMode":"unknown"}`,
	} {
		var patch FeatureAvailabilityPatch
		if err := json.Unmarshal([]byte(raw), &patch); err == nil {
			t.Fatalf("invalid homeHallMode patch accepted: %s", raw)
		}
	}
	var patch FeatureAvailabilityPatch
	if err := json.Unmarshal([]byte(`{"homeHallMode":"discover"}`), &patch); err != nil {
		t.Fatal(err)
	}
	result, err := patch.apply(before)
	if err != nil {
		t.Fatal(err)
	}
	if result.HomeHallMode != HomeHallModeDiscover {
		t.Fatalf("homeHallMode = %q, want %q", result.HomeHallMode, HomeHallModeDiscover)
	}
	if result.WelcomeEnabled != before.WelcomeEnabled || result.TeamsEnabled != before.TeamsEnabled {
		t.Fatalf("homeHallMode patch changed unrelated switches: %+v", result)
	}
}
