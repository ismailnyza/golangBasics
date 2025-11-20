package service

import (
	"fmt"
	"testing"
)

func TestGreetingService_Greet(t *testing.T) {
	service := NewGreetingService()

	testCases := []struct {
		name          string
		expectedMsg   string
		expectedErr   error
	}{
		{name: "Alice", expectedMsg: "Hello Alice", expectedErr: nil},
		{name: "Bob", expectedMsg: "Hello Bob", expectedErr: nil},
		{name: "Mallory", expectedMsg: "Hello Mallory", expectedErr: nil},
		{name: "Zoe", expectedMsg: "", expectedErr: fmt.Errorf("invalid input")},
		{name: "Xavier", expectedMsg: "", expectedErr: fmt.Errorf("invalid input")},
		{name: "nancy", expectedMsg: "", expectedErr: fmt.Errorf("invalid input")},
		{name: "mike", expectedMsg: "Hello mike", expectedErr: nil},
		{name: "", expectedMsg: "", expectedErr: fmt.Errorf("invalid input")},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			msg, err := service.Greet(tc.name)
			if msg != tc.expectedMsg {
				t.Errorf("expected message %q, got %q", tc.expectedMsg, msg)
			}
			if (err != nil && tc.expectedErr == nil) || (err == nil && tc.expectedErr != nil) || (err != nil && tc.expectedErr != nil && err.Error() != tc.expectedErr.Error()) {
				t.Errorf("expected error %v, got %v", tc.expectedErr, err)
			}
		})
	}
}
