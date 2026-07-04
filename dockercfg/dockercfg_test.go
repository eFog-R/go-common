package dockercfg

import (
	"encoding/base64"
	"testing"
)

func TestEncodeDecodeRoundTrip(t *testing.T) {
	c := New("registry.example.com", "alice", "s3cret", "alice@example.com")

	enc, err := c.Encode()
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}

	got, err := Decode(enc)
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}

	a, ok := got.Auths["registry.example.com"]
	if !ok {
		t.Fatal("registry missing after round trip")
	}
	if a.Username != "alice" || a.Password != "s3cret" || a.Email != "alice@example.com" {
		t.Errorf("unexpected creds: %+v", a)
	}

	wantAuth := base64.StdEncoding.EncodeToString([]byte("alice:s3cret"))
	if a.Auth != wantAuth {
		t.Errorf("auth = %q, want %q", a.Auth, wantAuth)
	}
}

func TestDecodeEmptyPlaceholder(t *testing.T) {
	// "e30K" is base64 for "{}\n", the placeholder used in the
	// docker-secret-replica manifest.
	c, err := Decode("e30K")
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if len(c.Auths) != 0 {
		t.Errorf("expected no auths, got %d", len(c.Auths))
	}
}

func TestAddOverwrites(t *testing.T) {
	c := New("reg", "old", "pw", "")
	c.Add("reg", "new", "pw2", "")
	if c.Auths["reg"].Username != "new" {
		t.Errorf("Add did not overwrite: %+v", c.Auths["reg"])
	}
}
