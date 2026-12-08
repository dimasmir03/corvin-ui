package broker

import (
	"errors"
	"strings"
	"testing"
)

func TestMarkUnavailableHidesAMQPCredentials(t *testing.T) {
	MarkUnavailable(errors.New("dial amqps://admin:secret@example.test:5671/: certificate expired"))
	status := Status()
	if strings.Contains(status.Error, "admin:secret") {
		t.Fatalf("credentials leaked in health error: %q", status.Error)
	}
	if !strings.Contains(status.Error, "certificate expired") {
		t.Fatalf("useful error detail was lost: %q", status.Error)
	}
}
