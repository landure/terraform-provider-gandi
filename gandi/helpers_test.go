package gandi

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/go-gandi/go-gandi/types"
)

func TestSplitID(t *testing.T) {
	source, domain, err := splitID("alice@example.com")
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if source != "alice" || domain != "example.com" {
		t.Fatalf("got %q %q", source, domain)
	}

	if _, _, err := splitID("invalid"); err == nil {
		t.Fatal("expected error for invalid id")
	}
}

func TestIsNotFound(t *testing.T) {
	if !isNotFound(&types.RequestError{StatusCode: http.StatusNotFound, Err: errors.New("x")}) {
		t.Fatal("expected not found")
	}
	if !isNotFound(&types.RequestError{StatusCode: http.StatusGone, Err: errors.New("x")}) {
		t.Fatal("expected gone")
	}
	if isNotFound(&types.RequestError{StatusCode: http.StatusBadRequest, Err: errors.New("x")}) {
		t.Fatal("did not expect not found")
	}
	if isNotFound(errors.New("other")) {
		t.Fatal("did not expect not found")
	}
}

func TestResourceSchemas(t *testing.T) {
	if err := resourceSimpleHostingVhost().InternalValidate(nil, true); err != nil {
		t.Fatalf("vhost schema: %v", err)
	}
	if err := resourceMailbox().InternalValidate(nil, true); err != nil {
		t.Fatalf("mailbox schema: %v", err)
	}
}

func TestEmailForwardingNotFoundSentinel(t *testing.T) {
	err := fmt.Errorf("%w: alice@example.com", errEmailForwardingNotFound)
	if !errors.Is(err, errEmailForwardingNotFound) {
		t.Fatal("expected sentinel match")
	}
}
