package core

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestCloudPackageMetadataRoundTrip(t *testing.T) {
	for _, sample := range []string{
		`{"name":"files","type":"cloud","private":false,"cloud":{"machine":{"type":"api"}}}`,
		`{"name":"internal","private":true}`,
		`{"name":"legacy"}`,
	} {
		path := filepath.Join(t.TempDir(), ".aux4")
		if err := os.WriteFile(path, []byte(sample), 0600); err != nil {
			t.Fatal(err)
		}
		p, err := ReadPackage(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := WritePackage(path, p); err != nil {
			t.Fatal(err)
		}
		out, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var original, written map[string]json.RawMessage
		if err := json.Unmarshal([]byte(sample), &original); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(out, &written); err != nil {
			t.Fatal(err)
		}
		for _, key := range []string{"type", "private", "cloud"} {
			if string(original[key]) != string(written[key]) {
				t.Fatalf("%s changed from %s to %s", key, original[key], written[key])
			}
		}
	}
}
