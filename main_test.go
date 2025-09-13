package main

import (
	"testing"
)

func TestExample(t *testing.T) {
	expected := "GoCube"
	actual := "GoCube"
	
	if actual != expected {
		t.Errorf("Expected %s, but got %s", expected, actual)
	}
}