package archive

import "testing"

var mediaTypeCases = map[string]bool{
	"application/zip":                    true,
	"Application/Zip; charset=binary":    true,
	"application/x-gtar":                 true,
	"application/x-compressed-tar":       true,
	"application/x-bzip1-compressed-tar": true,
	"application/x-lz4":                  true,
	"application/x-rar":                  true,
	"application/octet-stream":           false,
	"text/plain":                         false,
	"":                                   false,
	"not a type;;":                       false,
}

func TestIsMediaType(t *testing.T) {
	t.Parallel()
	for ct, want := range mediaTypeCases {
		if got := IsMediaType(ct); got != want {
			t.Errorf("IsMediaType(%q) = %v, want %v", ct, got, want)
		}
	}
}
