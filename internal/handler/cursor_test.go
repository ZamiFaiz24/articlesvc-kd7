package handler

import (
	"testing"
	"time"
)

func TestEncodeAndDecodeCursor(t *testing.T) {
	original := cursorData{
		CreatedAt: time.Date(
			2026, 1, 3, 10, 0, 0, 0,
			time.FixedZone("WIB", 7*60*60),
		),
		ID: "article-test-001",
	}

	token, err := encodeCursor(original)
	if err != nil {
		t.Fatalf("Failed to encode cursor: %v", err)
	}

	decoded, err := decodeCursor(token)
	if err != nil {
		t.Fatalf("Failed to decode cursor: %v", err)
	}

	if !decoded.CreatedAt.Equal(original.CreatedAt) {
		t.Errorf(
			"Expected CreatedAt %v, got %v",
			original.CreatedAt,
			decoded.CreatedAt,
		)
	}

	if decoded.ID != original.ID {
		t.Errorf(
			"Expected ID %s, got %s",
			original.ID,
			decoded.ID,
		)
	}
}

func TestDecodeInvalidCursor(t *testing.T) {
    invalidTokens := []string{
        "invalid-base64",
        "",
        "eyJpZCI6IiJ9",
    }

    for _, token := range invalidTokens {
        t.Run(token, func(t *testing.T) {
            _, err := decodeCursor(token)

            if err == nil {
                t.Error("Expected error for invalid cursor")
            }
        })
    }
}