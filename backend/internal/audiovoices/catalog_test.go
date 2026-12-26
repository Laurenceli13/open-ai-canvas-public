package audiovoices

import "testing"

func TestEmbeddedOfficialAudioCatalogs(t *testing.T) {
	want := map[string]int{"doubao": 301, "aliyun": 190, "tencent": 61}
	for provider, count := range want {
		voices, err := Voices(provider, "")
		if err != nil {
			t.Fatalf("%s: %v", provider, err)
		}
		if len(voices) != count {
			t.Fatalf("%s voices = %d, want %d", provider, len(voices), count)
		}
		if checksum, err := Checksum(provider); err != nil || len(checksum) != 64 {
			t.Fatalf("%s checksum = %q, err = %v", provider, checksum, err)
		}
	}
}

func TestAliyunCatalogDoesNotFallBackAcrossModels(t *testing.T) {
	voices, err := Voices("aliyun", "cosyvoice-v3-plus")
	if err != nil {
		t.Fatal(err)
	}
	if len(voices) == 0 {
		t.Fatal("expected v3-plus voices")
	}
	for _, voice := range voices {
		if voice.Model != "cosyvoice-v3-plus" {
			t.Fatalf("cross-model voice returned: %#v", voice)
		}
	}
	unknown, err := Voices("aliyun", "cosyvoice-future")
	if err != nil || len(unknown) != 0 {
		t.Fatalf("unknown model voices = %d, err = %v", len(unknown), err)
	}
}

func TestTencentVoiceTierDerivation(t *testing.T) {
	cases := map[string]string{
		"tencent:402000":              "super_natural_2",
		"tencent:502001":              "super_natural_1",
		"tencent:501000":              "large_model",
		"tencent:101001":              "premium",
		"tencent:100000001":           "clone_1",
		"tencent:200000400:WCHN-demo": "clone_2",
		"tencent:300000001":           "clone_basic",
		"tencent:unknown":             "default",
	}
	for voice, want := range cases {
		if got := VoiceTier("tencent-tts", voice); got != want {
			t.Errorf("VoiceTier(%q) = %q, want %q", voice, got, want)
		}
	}
	if got := VoiceTier("aliyun-cosyvoice", "aliyun:longanyang"); got != "" {
		t.Fatalf("non-Tencent tier = %q", got)
	}
}

func TestCatalogCompareReportsAddRemoveRename(t *testing.T) {
	old := []Voice{{ID: "1", Model: "m", Name: "A", Label: "旧名"}, {ID: "2", Model: "m", Name: "B", Label: "B"}}
	next := []Voice{{ID: "1", Model: "m", Name: "A", Label: "新名"}, {ID: "3", Model: "m", Name: "C", Label: "C"}}
	diff := Compare(old, next)
	if len(diff.Added) != 1 || diff.Added[0].ID != "3" || len(diff.Removed) != 1 || diff.Removed[0].ID != "2" || len(diff.Renamed) != 1 || diff.Renamed[0].ID != "1" {
		t.Fatalf("diff = %#v", diff)
	}
}
