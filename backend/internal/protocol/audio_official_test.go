package protocol

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOfficialAudioPackagesExposeHostAudioProtocols(t *testing.T) {
	for _, tc := range []struct {
		packageName string
		providerID  string
		authType    string
	}{
		{packageName: "tencent-tts.yingce-plugin", providerID: "tencent-tts", authType: "tc3"},
		{packageName: "aliyun-cosyvoice.yingce-plugin", providerID: "aliyun-cosyvoice", authType: "bearer"},
	} {
		t.Run(tc.providerID, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join("..", "..", "..", "plugin-packages", tc.packageName))
			if err != nil {
				t.Fatal(err)
			}
			pkg, err := ParsePluginPackage(data)
			if err != nil {
				t.Fatal(err)
			}
			adapters, err := LoadInstalledProviders(pkg.ManifestRaw, func(name string) (Adapter, bool) {
				return Builtins().Get(strings.TrimPrefix(strings.TrimSpace(name), "host:"))
			})
			if err != nil {
				t.Fatal(err)
			}
			var adapter Adapter
			for _, candidate := range adapters {
				if candidate.Metadata().ID == tc.providerID {
					adapter = candidate
					break
				}
			}
			if adapter == nil {
				t.Fatalf("provider %s is missing from %s", tc.providerID, tc.packageName)
			}
			metadata := adapter.Metadata()
			if metadata.ID != tc.providerID || metadata.Execution != "host:"+tc.providerID {
				t.Fatalf("metadata = %#v", metadata)
			}
			if len(metadata.Categories) != 1 || metadata.Categories[0] != CapabilityAudio {
				t.Fatalf("categories = %#v, want audio", metadata.Categories)
			}
			if metadata.Auth.Type != tc.authType {
				t.Fatalf("auth = %#v, want %s", metadata.Auth, tc.authType)
			}
		})
	}
}
