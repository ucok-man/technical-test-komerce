package main

import (
	"errors"
	"testing"
)

func TestCalculateMinBuses(t *testing.T) {
	tests := []struct {
		name        string
		familyCount int
		members     []int
		expected    int
		expectedErr error
	}{
		{
			name:        "Sample Case 1",
			familyCount: 5,
			members:     []int{1, 2, 4, 3, 3},
			expected:    4,
			expectedErr: nil,
		},
		{
			name:        "Sample Case 2",
			familyCount: 8,
			members:     []int{2, 3, 4, 4, 2, 1, 3, 1},
			expected:    5,
			expectedErr: nil,
		},
		{
			name:        "Family count mismatch",
			familyCount: 5,
			members:     []int{1, 5},
			expected:    0,
			expectedErr: ErrNotEqualMemberLength,
		},
		{
			name:        "Member in family have more than 4",
			familyCount: 4,
			members:     []int{4, 10, 5, 4},
			expected:    0,
			expectedErr: ErrOverflowMemberSize,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := calculateMinBuses(tt.familyCount, tt.members)

			// Check error
			if tt.expectedErr != nil {
				if !errors.Is(err, tt.expectedErr) {
					t.Errorf("Expected error %v, got %v", tt.expectedErr, err)
				}
				return
			}

			// Check no error when not expected
			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}

			// Check result
			if result != tt.expected {
				t.Errorf("calculateMinBuses(%d, %v) = %d, want %d",
					tt.familyCount, tt.members, result, tt.expected)
			}
		})
	}
}
