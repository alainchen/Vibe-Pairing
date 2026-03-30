package probe

import (
	"testing"
)

func TestDetectMTU_Formula(t *testing.T) {
	// Test the MTU inner calculation formula:
	// MTU_inner <= MTU_outer - 80
	testCases := []struct {
		outerMTU     int
		expectedInner int
	}{
		{1500, 1420},
		{1400, 1320},
		{1280, 1200},
		{650, 576}, // Should clamp to minimum
	}

	for _, tc := range testCases {
		inner := tc.outerMTU - nestedOverhead
		if inner < minMTU {
			inner = minMTU
		}
		if inner != tc.expectedInner {
			t.Errorf("outerMTU=%d: expected inner=%d, got=%d", tc.outerMTU, tc.expectedInner, inner)
		}
	}
}

func TestDetectMTU_Constants(t *testing.T) {
	t.Run("overhead_is_80", func(t *testing.T) {
		if nestedOverhead != 80 {
			t.Errorf("nestedOverhead should be 80, got %d", nestedOverhead)
		}
	})

	t.Run("min_mtu_is_576", func(t *testing.T) {
		if minMTU != 576 {
			t.Errorf("minMTU should be 576 (IPv4 minimum), got %d", minMTU)
		}
	})

	t.Run("max_mtu_is_1500", func(t *testing.T) {
		if maxMTU != 1500 {
			t.Errorf("maxMTU should be 1500 (Ethernet standard), got %d", maxMTU)
		}
	})
}

// Note: DetectMTU() requires network access and is tested as an integration test.
// Run with: go test -run TestDetectMTU_Integration -tags=integration
