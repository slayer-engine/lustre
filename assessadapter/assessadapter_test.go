// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1
package assessadapter

import (
	"testing"

	"github.com/slayer-engine/lustre"
	"github.com/slayer-engine/scrith/assess"
)

// convertOne converts a single parameter and returns its only control.
func convertOne(t *testing.T, param assess.ParamSpec, values assess.SpecValues) lustre.Control {
	t.Helper()
	got := FromSpecDescriptor(assess.SpecDescriptor{Params: []assess.ParamSpec{param}}, values)
	if len(got) != 1 {
		t.Fatalf("got %d controls, want 1", len(got))
	}
	return got[0]
}

// TestFloatParamShowsValueAndUnit
//
//	tests: FromSpecDescriptor
//	behaviour: a float parameter becomes an enabled stepper showing two decimals and its unit
//	ft:id=lustre.assessadapter.float_with_unit
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestFloatParamShowsValueAndUnit(t *testing.T) {
	param := assess.ParamSpec{Name: "bore", Label: "Bore", Kind: assess.ParamFloat, Unit: "mm", Min: 1, Max: 9}
	got := convertOne(t, param, assess.SpecValues{"bore": 1.5})
	want := lustre.Control{ID: "bore", Label: "Bore", Role: lustre.RoleStepper, ValueText: "1.50 mm", Enabled: true}
	if got != want {
		t.Fatalf("control = %+v, want %+v", got, want)
	}
}

// TestFloatParamWithoutUnitShowsBareValue
//
//	tests: FromSpecDescriptor
//	behaviour: a float parameter with no unit shows the bare number and a missing value shows zero
//	anti-test of: TestFloatParamShowsValueAndUnit
//	ft:id=lustre.assessadapter.float_without_unit
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestFloatParamWithoutUnitShowsBareValue(t *testing.T) {
	param := assess.ParamSpec{Name: "bore", Kind: assess.ParamFloat}
	if got := convertOne(t, param, assess.SpecValues{"bore": 1.5}); got.ValueText != "1.50" {
		t.Fatalf("ValueText = %q, want %q", got.ValueText, "1.50")
	}
	if got := convertOne(t, param, assess.SpecValues{}); got.ValueText != "0.00" {
		t.Fatalf("missing ValueText = %q, want %q", got.ValueText, "0.00")
	}
}

// TestIntParamShowsValueAndUnit
//
//	tests: FromSpecDescriptor
//	behaviour: an int parameter becomes a stepper showing the whole number and its unit
//	ft:id=lustre.assessadapter.int_with_unit
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestIntParamShowsValueAndUnit(t *testing.T) {
	param := assess.ParamSpec{Name: "cylinders", Kind: assess.ParamInt, Unit: "pcs"}
	got := convertOne(t, param, assess.SpecValues{"cylinders": 8})
	if got.Role != lustre.RoleStepper || got.ValueText != "8 pcs" {
		t.Fatalf("control = %+v, want stepper with 8 pcs", got)
	}
}

// TestIntParamWithoutUnitShowsBareInteger
//
//	tests: FromSpecDescriptor
//	behaviour: an int parameter with no unit shows a bare integer, never decimals
//	anti-test of: TestIntParamShowsValueAndUnit
//	ft:id=lustre.assessadapter.int_without_unit
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestIntParamWithoutUnitShowsBareInteger(t *testing.T) {
	param := assess.ParamSpec{Name: "cylinders", Kind: assess.ParamInt}
	if got := convertOne(t, param, assess.SpecValues{"cylinders": 8}); got.ValueText != "8" {
		t.Fatalf("ValueText = %q, want %q", got.ValueText, "8")
	}
	if got := convertOne(t, param, assess.SpecValues{}); got.ValueText != "0" {
		t.Fatalf("missing ValueText = %q, want %q", got.ValueText, "0")
	}
}

// TestBoolParamTrueIsOnToggle
//
//	tests: FromSpecDescriptor
//	behaviour: a true bool parameter becomes a toggle control reading On
//	ft:id=lustre.assessadapter.bool_on
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestBoolParamTrueIsOnToggle(t *testing.T) {
	param := assess.ParamSpec{Name: "turbo", Kind: assess.ParamBool}
	got := convertOne(t, param, assess.SpecValues{"turbo": true})
	if got.Role != lustre.RoleToggle || got.ValueText != "On" {
		t.Fatalf("control = %+v, want toggle reading On", got)
	}
}

// TestBoolParamFalseOrMissingIsOff
//
//	tests: FromSpecDescriptor
//	behaviour: a false or absent bool parameter reads Off while staying a toggle
//	anti-test of: TestBoolParamTrueIsOnToggle
//	ft:id=lustre.assessadapter.bool_off
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestBoolParamFalseOrMissingIsOff(t *testing.T) {
	param := assess.ParamSpec{Name: "turbo", Kind: assess.ParamBool}
	for name, values := range map[string]assess.SpecValues{
		"false":   {"turbo": false},
		"missing": {},
	} {
		got := convertOne(t, param, values)
		if got.Role != lustre.RoleToggle || got.ValueText != "Off" {
			t.Fatalf("%s: control = %+v, want toggle reading Off", name, got)
		}
	}
}

// TestEnumParamShowsChosenValueAsChoice
//
//	tests: FromSpecDescriptor
//	behaviour: an enum parameter becomes a choice control showing the selected string
//	ft:id=lustre.assessadapter.enum_value
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestEnumParamShowsChosenValueAsChoice(t *testing.T) {
	param := assess.ParamSpec{Name: "fuel", Kind: assess.ParamEnum, Choices: []string{"petrol", "diesel"}}
	got := convertOne(t, param, assess.SpecValues{"fuel": "diesel"})
	if got.Role != lustre.RoleChoice || got.ValueText != "diesel" {
		t.Fatalf("control = %+v, want choice reading diesel", got)
	}
}

// TestEnumParamValueChangesTextAndNumbersStayStepper
//
//	tests: FromSpecDescriptor
//	behaviour: another enum value changes the text, and a numeric kind never becomes a choice
//	anti-test of: TestEnumParamShowsChosenValueAsChoice
//	ft:id=lustre.assessadapter.enum_distinct
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestEnumParamValueChangesTextAndNumbersStayStepper(t *testing.T) {
	enum := assess.ParamSpec{Name: "fuel", Kind: assess.ParamEnum, Choices: []string{"petrol", "diesel"}}
	if got := convertOne(t, enum, assess.SpecValues{"fuel": "petrol"}); got.ValueText != "petrol" {
		t.Fatalf("ValueText = %q, want petrol", got.ValueText)
	}
	if got := convertOne(t, enum, assess.SpecValues{}); got.Role != lustre.RoleChoice || got.ValueText != "" {
		t.Fatalf("missing enum = %+v, want empty choice", got)
	}
	if got := convertOne(t, enum, assess.SpecValues{"fuel": "  petrol "}); got.ValueText != "petrol" {
		t.Fatalf("padded ValueText = %q, want trimmed petrol", got.ValueText)
	}
	number := assess.ParamSpec{Name: "fuel", Kind: assess.ParamFloat}
	if got := convertOne(t, number, assess.SpecValues{"fuel": 2.0}); got.Role != lustre.RoleStepper {
		t.Fatalf("float role = %v, want stepper", got.Role)
	}
}

// TestEmptyLabelFallsBackToName
//
//	tests: FromSpecDescriptor
//	behaviour: a parameter with no label is shown under its name
//	ft:id=lustre.assessadapter.label_fallback
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestEmptyLabelFallsBackToName(t *testing.T) {
	param := assess.ParamSpec{Name: "stroke", Kind: assess.ParamFloat}
	if got := convertOne(t, param, nil); got.Label != "stroke" || got.ID != "stroke" {
		t.Fatalf("control = %+v, want label and id stroke", got)
	}
}

// TestLabelOverridesNameAndOrderIsKept
//
//	tests: FromSpecDescriptor
//	behaviour: a given label wins over the name, and controls keep parameter order
//	anti-test of: TestEmptyLabelFallsBackToName
//	ft:id=lustre.assessadapter.label_and_order
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestLabelOverridesNameAndOrderIsKept(t *testing.T) {
	desc := assess.SpecDescriptor{Params: []assess.ParamSpec{
		{Name: "stroke", Label: "Stroke length", Kind: assess.ParamFloat},
		{Name: "turbo", Kind: assess.ParamBool},
	}}
	got := FromSpecDescriptor(desc, assess.SpecValues{})
	if len(got) != 2 || got[0].Label != "Stroke length" || got[0].ID != "stroke" || got[1].ID != "turbo" {
		t.Fatalf("controls = %+v, want stroke (Stroke length) then turbo", got)
	}
}

// TestNoParamsYieldsNoControls
//
//	tests: FromSpecDescriptor
//	behaviour: a descriptor with no parameters yields an empty, non-nil control list
//	ft:id=lustre.assessadapter.empty
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=already-negative-case
//	added: 2026-12-20
func TestNoParamsYieldsNoControls(t *testing.T) {
	got := FromSpecDescriptor(assess.SpecDescriptor{Family: "empty"}, nil)
	if got == nil || len(got) != 0 {
		t.Fatalf("controls = %#v, want empty non-nil slice", got)
	}
}
