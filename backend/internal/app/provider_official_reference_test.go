package app

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"gorm.io/gorm"

	"yingce/backend/internal/database"
	"yingce/backend/internal/model"
	"yingce/backend/internal/repository"
)

func newOfficialReferenceTestService(t *testing.T) (*Service, *gorm.DB, string) {
	t.Helper()
	db := newSQLiteTestDB(t)
	if err := database.MigrateSchema(db); err != nil {
		t.Fatal(err)
	}
	dataDir := t.TempDir()
	return New(repository.New(db), dataDir), db, dataDir
}

func officialReferenceTestPNG(t *testing.T) []byte {
	t.Helper()
	value := image.NewRGBA(image.Rect(0, 0, 2, 3))
	value.Set(0, 0, color.RGBA{R: 255, A: 255})
	var output bytes.Buffer
	if err := png.Encode(&output, value); err != nil {
		t.Fatal(err)
	}
	return output.Bytes()
}

func officialReferenceTestServer(t *testing.T, handler http.HandlerFunc) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	t.Setenv("CANVAS_ALLOW_PRIVATE_UPSTREAMS", "true")
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		requests.Add(1)
		handler(writer, request)
	}))
	t.Cleanup(server.Close)
	return server, &requests
}

func officialReferenceDataDirSnapshot(t *testing.T, root string) string {
	t.Helper()
	var entries []string
	if err := filepath.WalkDir(root, func(current string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(root, current)
		if err != nil {
			return err
		}
		entries = append(entries, fmt.Sprintf("%s:%t", relative, entry.IsDir()))
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	return strings.Join(entries, "\n")
}

func TestOfficialRemoteReferenceURLPolicy(t *testing.T) {
	payload := officialReferenceTestPNG(t)
	server, requests := officialReferenceTestServer(t, func(writer http.ResponseWriter, _ *http.Request) {
		writer.Header().Set("Content-Type", "image/png")
		_, _ = writer.Write(payload)
	})
	service, db, _ := newOfficialReferenceTestService(t)
	for _, policy := range []string{"on_demand", "url_only"} {
		official := model.OfficialAsset{
			ID: "official-" + policy, ExternalURL: server.URL + "/pose.png",
			MediaType: model.OfficialAssetMediaTypeImage, Status: model.OfficialAssetStatusPublished,
			RemoteReferencePolicy: policy,
		}
		if err := db.Create(&official).Error; err != nil {
			t.Fatal(err)
		}
		input := canvasGenerationInput{
			Mode: "image",
			ReferenceImages: []providerMedia{{
				OfficialAssetID: official.ID, Type: "image/*",
				URL: "https://forged.example.invalid/image.png", DataURL: "data:image/png;base64,Zm9yZ2Vk",
			}},
		}
		if err := service.hydrateGenerationMedia("user-1", &input, providerMediaHydrationPolicy{preferURL: true}); err != nil {
			t.Fatalf("%s URL delivery failed: %v", policy, err)
		}
		media := input.ReferenceImages[0]
		if media.URL != official.ExternalURL || media.DataURL != "" || media.MimeType != "image/png" {
			t.Fatalf("%s URL delivery = %#v", policy, media)
		}
	}
	if got := requests.Load(); got != 0 {
		t.Fatalf("URL delivery read the remote image %d times", got)
	}
}

func TestOfficialRemoteReferenceURLOnlyRejectsByteDelivery(t *testing.T) {
	payload := officialReferenceTestPNG(t)
	server, requests := officialReferenceTestServer(t, func(writer http.ResponseWriter, _ *http.Request) {
		writer.Header().Set("Content-Type", "image/png")
		_, _ = writer.Write(payload)
	})
	service, db, _ := newOfficialReferenceTestService(t)
	official := model.OfficialAsset{
		ID: "official-url-only", ExternalURL: server.URL + "/pose.png",
		MediaType: model.OfficialAssetMediaTypeImage, Status: model.OfficialAssetStatusPublished,
		RemoteReferencePolicy: "url_only",
	}
	if err := db.Create(&official).Error; err != nil {
		t.Fatal(err)
	}
	media := providerMedia{OfficialAssetID: official.ID, Type: "image/*"}
	err := service.hydrateProviderMedia("user-1", &media, providerMediaHydrationPolicy{forceBase64: true})
	if err == nil || !strings.Contains(err.Error(), "仅允许远程 URL") {
		t.Fatalf("url_only Base64 error = %v", err)
	}
	if got := requests.Load(); got != 0 {
		t.Fatalf("url_only source was read %d times", got)
	}
	if media.DataURL != "" || media.URL != "" {
		t.Fatalf("url_only rejection retained media delivery: %#v", media)
	}
}

func TestOfficialRemoteReferenceOnDemandFetchIsTaskScoped(t *testing.T) {
	payload := officialReferenceTestPNG(t)
	server, requests := officialReferenceTestServer(t, func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/pose.png" {
			http.NotFound(writer, request)
			return
		}
		writer.Header().Set("Content-Type", "image/png")
		_, _ = writer.Write(payload)
	})
	service, db, dataDir := newOfficialReferenceTestService(t)
	official := model.OfficialAsset{
		ID: "official-on-demand", ExternalURL: server.URL + "/pose.png",
		MediaType: model.OfficialAssetMediaTypeImage, Status: model.OfficialAssetStatusPublished,
		RemoteReferencePolicy: "on_demand",
	}
	if err := db.Create(&official).Error; err != nil {
		t.Fatal(err)
	}
	beforeDataDir := officialReferenceDataDirSnapshot(t, dataDir)
	forged := providerMedia{
		OfficialAssetID: official.ID, Type: "image/*",
		URL: server.URL + "/forged.png", DataURL: "data:image/png;base64,Zm9yZ2Vk",
	}
	input := canvasGenerationInput{Mode: "image", ReferenceImages: []providerMedia{forged, forged}}
	if err := service.hydrateGenerationMedia("user-1", &input, providerMediaHydrationPolicy{forceBase64: true, maxBytes: 1024}); err != nil {
		t.Fatal(err)
	}
	want := dataURL("image/png", payload)
	for index, media := range input.ReferenceImages {
		if media.URL != "" || media.DataURL != want || media.Width != 2 || media.Height != 3 || media.Bytes != int64(len(payload)) {
			t.Fatalf("reference %d = %#v", index, media)
		}
	}
	if got := requests.Load(); got != 1 {
		t.Fatalf("duplicate official references fetched %d times, want 1", got)
	}
	var resources int64
	if err := db.Model(&model.Resource{}).Count(&resources).Error; err != nil {
		t.Fatal(err)
	}
	if resources != 0 {
		t.Fatalf("official reference created %d resource rows", resources)
	}
	if afterDataDir := officialReferenceDataDirSnapshot(t, dataDir); afterDataDir != beforeDataDir {
		t.Fatalf("official reference persisted files:\nbefore:\n%s\nafter:\n%s", beforeDataDir, afterDataDir)
	}
}

func TestOfficialRemoteReferenceRejectsUnavailableAssets(t *testing.T) {
	service, db, _ := newOfficialReferenceTestService(t)
	now := time.Now()
	assets := []model.OfficialAsset{
		{ID: "draft", ExternalURL: "https://example.com/a.png", MediaType: model.OfficialAssetMediaTypeImage, Status: model.OfficialAssetStatusDraft, RemoteReferencePolicy: "on_demand"},
		{ID: "video", ExternalURL: "https://example.com/a.mp4", MediaType: model.OfficialAssetMediaTypeVideo, Status: model.OfficialAssetStatusPublished, RemoteReferencePolicy: "on_demand"},
		{ID: "deleted", ExternalURL: "https://example.com/a.png", MediaType: model.OfficialAssetMediaTypeImage, Status: model.OfficialAssetStatusPublished, RemoteReferencePolicy: "on_demand", DeletedAt: &now},
		{ID: "missing-url", MediaType: model.OfficialAssetMediaTypeImage, Status: model.OfficialAssetStatusPublished, RemoteReferencePolicy: "on_demand"},
	}
	for index := range assets {
		if err := db.Create(&assets[index]).Error; err != nil {
			t.Fatal(err)
		}
	}
	for _, asset := range assets {
		media := providerMedia{OfficialAssetID: asset.ID, Type: "image/*"}
		if err := service.hydrateProviderMedia("user-1", &media, providerMediaHydrationPolicy{preferURL: true}); err == nil {
			t.Fatalf("unavailable official asset %q was accepted", asset.ID)
		}
	}
	conflict := providerMedia{OfficialAssetID: "draft", StorageKey: "resource:other", Type: "image/*"}
	if err := service.hydrateProviderMedia("user-1", &conflict, providerMediaHydrationPolicy{preferURL: true}); err == nil {
		t.Fatal("conflicting official and resource references were accepted")
	}
	videoInput := canvasGenerationInput{Mode: "video", ReferenceVideos: []providerMedia{{OfficialAssetID: "video", Type: "video/*"}}}
	if err := service.hydrateGenerationMedia("user-1", &videoInput, providerMediaHydrationPolicy{preferURL: true}); err == nil {
		t.Fatal("official asset was accepted as a video reference")
	}
	maskInput := canvasGenerationInput{Mode: "image", Mask: &providerMedia{OfficialAssetID: "draft", Type: "image/*"}}
	if err := service.hydrateGenerationMedia("user-1", &maskInput, providerMediaHydrationPolicy{preferURL: true}); err == nil {
		t.Fatal("official asset was accepted as an image mask")
	}
}

func TestOfficialRemoteReferenceFetchFailures(t *testing.T) {
	payload := officialReferenceTestPNG(t)
	server, _ := officialReferenceTestServer(t, func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/large.png":
			writer.Header().Set("Content-Type", "image/png")
			_, _ = writer.Write(payload)
		case "/html.png":
			writer.Header().Set("Content-Type", "image/png")
			_, _ = writer.Write([]byte("<html>not an image</html>"))
		default:
			http.Error(writer, "upstream failed", http.StatusBadGateway)
		}
	})
	service, db, _ := newOfficialReferenceTestService(t)
	cases := []struct {
		id, path, want string
		maxBytes       int64
	}{
		{id: "large", path: "/large.png", want: "超过", maxBytes: 32},
		{id: "html", path: "/html.png", want: "不是有效图片", maxBytes: 1024},
		{id: "status", path: "/status.png", want: "HTTP 502", maxBytes: 1024},
	}
	for _, testCase := range cases {
		official := model.OfficialAsset{
			ID: "official-" + testCase.id, ExternalURL: server.URL + testCase.path,
			MediaType: model.OfficialAssetMediaTypeImage, Status: model.OfficialAssetStatusPublished,
			RemoteReferencePolicy: "on_demand",
		}
		if err := db.Create(&official).Error; err != nil {
			t.Fatal(err)
		}
		media := providerMedia{OfficialAssetID: official.ID, Type: "image/*"}
		err := service.hydrateProviderMedia("user-1", &media, providerMediaHydrationPolicy{forceBase64: true, maxBytes: testCase.maxBytes})
		if err == nil || !strings.Contains(err.Error(), testCase.want) {
			t.Fatalf("%s error = %v, want substring %q", testCase.id, err, testCase.want)
		}
		if media.DataURL != "" || media.URL != "" {
			t.Fatalf("%s failure retained media delivery: %#v", testCase.id, media)
		}
	}
}

func TestOfficialSharedResourceReferenceUsesResourceDelivery(t *testing.T) {
	service, db, dataDir := newOfficialReferenceTestService(t)
	payload := officialReferenceTestPNG(t)
	dir := filepath.Join(dataDir, "resources", "users", "admin", "image")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "shared.png"), payload, 0o644); err != nil {
		t.Fatal(err)
	}
	resource := model.Resource{
		ID: "official-shared-resource", UserID: "admin", Kind: model.OfficialAssetMediaTypeImage,
		Status: model.ResourceStatusReady, Provider: "local", ObjectKey: "users/admin/image/shared.png",
		MimeType: "image/png", Size: int64(len(payload)), Width: 2, Height: 3,
	}
	if err := db.Create(&resource).Error; err != nil {
		t.Fatal(err)
	}
	official := model.OfficialAsset{
		ID: "official-shared", ResourceID: resource.ID,
		MediaType: model.OfficialAssetMediaTypeImage, Status: model.OfficialAssetStatusPublished,
		RemoteReferencePolicy: model.OfficialAssetRemoteReferencePolicyURLOnly,
	}
	if err := db.Create(&official).Error; err != nil {
		t.Fatal(err)
	}
	media := providerMedia{OfficialAssetID: official.ID, Type: "image/*"}
	if err := service.hydrateProviderMedia("viewer", &media, providerMediaHydrationPolicy{forceBase64: true}); err != nil {
		t.Fatal(err)
	}
	if media.StorageKey != "resource:"+resource.ID || media.DataURL != dataURL("image/png", payload) || media.Width != 2 || media.Height != 3 {
		t.Fatalf("shared official media = %#v", media)
	}
	var resources int64
	if err := db.Model(&model.Resource{}).Count(&resources).Error; err != nil {
		t.Fatal(err)
	}
	if resources != 1 {
		t.Fatalf("shared official reference created resources: %d", resources)
	}
}

func TestOfficialOnDemandReferenceHonorsModelImageLimits(t *testing.T) {
	payload := officialReferenceTestPNG(t)
	server, _ := officialReferenceTestServer(t, func(writer http.ResponseWriter, _ *http.Request) {
		writer.Header().Set("Content-Type", "image/png")
		_, _ = writer.Write(payload)
	})
	service, db, _ := newOfficialReferenceTestService(t)
	official := model.OfficialAsset{
		ID: "official-model-limit", ExternalURL: server.URL + "/pose.png",
		MediaType: model.OfficialAssetMediaTypeImage, Status: model.OfficialAssetStatusPublished,
		RemoteReferencePolicy: model.OfficialAssetRemoteReferencePolicyOnDemand,
	}
	if err := db.Create(&official).Error; err != nil {
		t.Fatal(err)
	}
	limits := ImageReferenceConfig{MaxImages: 1, MaxImageBytes: int64(len(payload) - 1)}
	input := canvasGenerationInput{
		Mode: "image",
		Config: providerConfig{CapabilityConfig: &ModelCapabilityConfig{
			Version: 1,
			Image:   &ImageCapabilityConfig{References: limits},
		}},
		ReferenceImages: []providerMedia{{OfficialAssetID: official.ID, Type: "image/*"}},
	}
	err := service.hydrateGenerationMedia("user", &input, providerMediaHydrationPolicy{forceBase64: true})
	if err == nil || !strings.Contains(err.Error(), "超过当前模型大小限制") {
		t.Fatalf("model image size limit error = %v", err)
	}
	if input.ReferenceImages[0].DataURL != "" || input.ReferenceImages[0].URL != "" {
		t.Fatalf("oversized official reference retained delivery: %#v", input.ReferenceImages[0])
	}
}

func TestOfficialOnDemandReferenceHonorsTaskTotalBudget(t *testing.T) {
	payload := officialReferenceTestPNG(t)
	server, requests := officialReferenceTestServer(t, func(writer http.ResponseWriter, _ *http.Request) {
		writer.Header().Set("Content-Type", "image/png")
		_, _ = writer.Write(payload)
	})
	service, db, _ := newOfficialReferenceTestService(t)
	official := model.OfficialAsset{
		ID: "official-task-budget", ExternalURL: server.URL + "/pose.png",
		MediaType: model.OfficialAssetMediaTypeImage, Status: model.OfficialAssetStatusPublished,
		RemoteReferencePolicy: model.OfficialAssetRemoteReferencePolicyOnDemand,
	}
	if err := db.Create(&official).Error; err != nil {
		t.Fatal(err)
	}
	cache := officialReferenceCache{
		"already-loaded": {bytes: officialReferenceTaskBudget - 10, dataURL: "data:image/png;base64,AA==", mimeType: "image/png"},
	}
	media := providerMedia{OfficialAssetID: official.ID, Type: "image/*"}
	err := service.hydrateOfficialProviderMedia("user", &media, providerMediaHydrationPolicy{forceBase64: true}, cache)
	if err == nil || !strings.Contains(err.Error(), "总量超过 128MB") {
		t.Fatalf("task memory budget error = %v", err)
	}
	if requests.Load() != 1 {
		t.Fatalf("task memory budget fetch requests = %d, want 1", requests.Load())
	}
	if media.DataURL != "" || media.URL != "" {
		t.Fatalf("task memory budget retained media: %#v", media)
	}

	fullCache := officialReferenceCache{
		"already-loaded": {bytes: officialReferenceTaskBudget, dataURL: "data:image/png;base64,AA==", mimeType: "image/png"},
	}
	before := requests.Load()
	err = service.hydrateOfficialProviderMedia("user", &media, providerMediaHydrationPolicy{forceBase64: true}, fullCache)
	if err == nil || !strings.Contains(err.Error(), "总量超过 128MB") {
		t.Fatalf("full task memory budget error = %v", err)
	}
	if requests.Load() != before {
		t.Fatalf("full task memory budget performed remote read: %d -> %d", before, requests.Load())
	}
}
