package ecommerceskills

import "testing"

func TestMethodDigestNormalizesLineEndings(t *testing.T) {
	if got, want := methodDigest([]byte("line one\r\nline two\r\n")), methodDigest([]byte("line one\nline two\n")); got != want {
		t.Fatalf("digest = %s, want %s", got, want)
	}
}
