package zookeeper

import (
	"testing"
)

func TestExtractShardIDFromID_ValidIDs(t *testing.T) {
	zk := &ZooKeeper{}

	testCases := []struct {
		id       int64
		expected int
		desc     string
	}{
		{1024, 1, "Simple case: ID with shard 1"},
		{2048, 2, "Simple case: ID with shard 2"},
		{10240, 10, "Simple case: ID with shard 10"},
		{1048576, 1024, "Larger shard ID"},
		{8378368, 8182, "Large shard ID case"}, // (8378368 >> 10) & 0x1FFF = 8182
	}

	for _, tc := range testCases {
		result, err := zk.ExtractShardIDFromID(tc.id)
		if err != nil {
			t.Errorf("Case '%s': Unexpected error for ID %d: %v", tc.desc, tc.id, err)
			continue
		}

		if result != tc.expected {
			t.Errorf("Case '%s': Expected shard ID %d for ID %d, got %d", tc.desc, tc.expected, tc.id, result)
		}
	}
}

func TestExtractShardIDFromID_InvalidIDs(t *testing.T) {
	zk := &ZooKeeper{}

	testCases := []struct {
		id   int64
		desc string
	}{
		{0, "Zero ID"},
		{-1, "Negative ID"},
		{-12345, "Large negative ID"},
	}

	for _, tc := range testCases {
		_, err := zk.ExtractShardIDFromID(tc.id)
		if err == nil {
			t.Errorf("Case '%s': Expected error for invalid ID %d, got nil", tc.desc, tc.id)
		}

		expectedErrorMsg := "invalid ID: must be positive"
		if err.Error() != expectedErrorMsg {
			t.Errorf("Case '%s': Expected error message '%s', got '%s'", tc.desc, expectedErrorMsg, err.Error())
		}
	}
}

func TestExtractShardIDFromID_EdgeCases(t *testing.T) {
	zk := &ZooKeeper{}

	testCases := []struct {
		id          int64
		expectError bool
		desc        string
	}{
		{1, true, "Minimum positive ID - results in shard 0 which is invalid"},
		{1023, true, "Just under 1024 - results in shard 0 which is invalid"},
		{1024, false, "Minimum ID for shard 1"},
		{8388608, true, "ID that would result in shard ID > 8191"},
	}

	for _, tc := range testCases {
		result, err := zk.ExtractShardIDFromID(tc.id)
		
		if tc.expectError {
			if err == nil {
				t.Errorf("Case '%s': Expected error for ID %d, got nil", tc.desc, tc.id)
			}
		} else {
			if err != nil {
				t.Errorf("Case '%s': Unexpected error for ID %d: %v", tc.desc, tc.id, err)
			}
			
			// Verify shard ID is in valid range
			if result < 1 || result > 8191 {
				t.Errorf("Case '%s': Shard ID %d is out of valid range (1-8191)", tc.desc, result)
			}
		}
	}
}

func TestExtractShardIDFromID_BitManipulation(t *testing.T) {
	zk := &ZooKeeper{}

	// Test the bit manipulation directly
	// ID format: [timestamp bits][shard_id: 10 bits][sequence: 10 bits]
	// To extract shard ID: (id >> 10) & 0x1FFF (where 0x1FFF = 8191)

	testCases := []struct {
		id       int64
		expected int
		desc     string
	}{
		// Shard ID = 1, Sequence = 0: 1 << 10 = 1024
		{1024, 1, "Shard 1, sequence 0"},
		// Shard ID = 1, Sequence = 500: (1 << 10) + 500 = 1524
		{1524, 1, "Shard 1, sequence 500"},
		// Shard ID = 100, Sequence = 0: 100 << 10 = 102400
		{102400, 100, "Shard 100, sequence 0"},
		// Shard ID = 8188, Sequence = 1023: (8188 << 10) + 1023 = 8384511
		{8384511, 8188, "Large shard ID, max sequence"},
	}

	for _, tc := range testCases {
		result, err := zk.ExtractShardIDFromID(tc.id)
		if err != nil {
			t.Errorf("Case '%s': Unexpected error for ID %d: %v", tc.desc, tc.id, err)
			continue
		}

		if result != tc.expected {
			t.Errorf("Case '%s': Expected shard ID %d for ID %d, got %d", tc.desc, tc.expected, tc.id, result)
		}

		// Verify the bit manipulation manually
		expectedManual := int((tc.id >> 10) & 0x1FFF)
		if result != expectedManual {
			t.Errorf("Case '%s': Bit manipulation mismatch for ID %d: method returned %d, manual calc %d", tc.desc, tc.id, result, expectedManual)
		}
	}
}

func TestExtractShardIDFromID_LargeNumbers(t *testing.T) {
	zk := &ZooKeeper{}

	// Test with larger numbers that include timestamp bits
	testCases := []struct {
		id   int64
		desc string
	}{
		{1000000000, "Large timestamp with embedded shard"},
		{9223372036854775807, "Maximum int64 value"},
	}

	for _, tc := range testCases {
		result, err := zk.ExtractShardIDFromID(tc.id)
		
		// The result should either be valid or give a proper error
		if err != nil {
			// Should be a shard ID range error
			if !contains(err.Error(), "invalid shard ID") {
				t.Errorf("Case '%s': Expected shard ID range error for ID %d, got: %v", tc.desc, tc.id, err)
			}
		} else {
			// Should be in valid range
			if result < 1 || result > 8191 {
				t.Errorf("Case '%s': Invalid shard ID %d for ID %d (should be 1-8191)", tc.desc, result, tc.id)
			}
		}
	}
}

// Helper function to check if a string contains a substring
func contains(haystack, needle string) bool {
	return len(haystack) >= len(needle) && 
		   (haystack[:len(needle)] == needle || 
		    (len(haystack) > len(needle) && contains(haystack[1:], needle)))
}