package auth

import "testing"

func TestSealerRoundTrip(t *testing.T) {
	s := NewSealer([]byte("an instance secret of enough length"))
	sealed, err := s.Seal("hunter22")
	if err != nil {
		t.Fatal(err)
	}
	if got, err := s.Open(sealed); err != nil || got != "hunter22" {
		t.Fatalf("got %q %v", got, err)
	}
	if again, _ := s.Seal("hunter22"); again == sealed {
		t.Fatal("sealing twice must use a fresh nonce")
	}
	if _, err := NewSealer([]byte("a different secret entirely!!")).Open(sealed); err == nil {
		t.Fatal("another instance's key must not open it")
	}
}
