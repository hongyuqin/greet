package logic

import (
	"context"
	"testing"

	"greet/internal/svc"
	"greet/internal/types"
)

func TestGreet(t *testing.T) {
	logic := NewGreetLogic(context.Background(), &svc.ServiceContext{})

	resp, err := logic.Greet(&types.Request{Name: "you"})
	if err != nil {
		t.Fatalf("Greet() returned error: %v", err)
	}

	want := "Hello, you!"
	if resp.Message != want {
		t.Fatalf("Greet() message = %q, want %q", resp.Message, want)
	}
}
