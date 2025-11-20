package main

import "testing"

func Test_flattenJSON(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		jsonData map[string]any
		prefix   string
		sep      string
		want     flatJSON
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := flattenJSON(tt.jsonData, tt.prefix, tt.sep)
			// TODO: update the condition below to compare got with tt.want.
			if true {
				t.Errorf("flattenJSON() = %v, want %v", got, tt.want)
			}
		})
	}
}
