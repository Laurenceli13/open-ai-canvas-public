package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"yingce/backend/internal/auth"
	"yingce/backend/internal/database"
	"yingce/backend/internal/model"
	"yingce/backend/internal/repository"
	"yingce/backend/internal/service"
)

func TestPoseLibraryAdultContentRequiresSessionConfirmation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	dir := t.TempDir()
	db, err := gorm.Open(sqlite.Open(filepath.Join(dir, "pose-adult.db")), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := database.MigrateSchema(db); err != nil {
		t.Fatal(err)
	}
	user := model.User{ID: "pose-adult-user", Username: "pose-adult-user", Role: model.UserRoleUser, Status: model.UserStatusActive}
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	session := model.AuthSession{ID: "pose-adult-session", UserID: user.ID, TokenHash: auth.HashToken("pose-token"), ExpiresAt: time.Now().Add(time.Hour)}
	if err := db.Create(&session).Error; err != nil {
		t.Fatal(err)
	}
	items := []model.PoseLibraryItem{
		{ID: "pose-general", SourceKey: "ai-pose-gallery-zh", ExternalKey: "general", GroupKey: "general", System: "全身单人", Category: "站姿", Name: "普通姿势", Angle: "正面", Enabled: true, Status: model.PoseLibraryStatusReady, ContentRating: model.ContentRatingGeneral},
		{ID: "pose-adult", SourceKey: "ai-pose-gallery-zh", ExternalKey: "adult", GroupKey: "adult", System: "双人互动", Category: "靠近与互动", Name: "成人姿势", Angle: "正面", Enabled: true, Status: model.PoseLibraryStatusReady, ContentRating: model.ContentRatingAdult},
	}
	if err := db.Create(&items).Error; err != nil {
		t.Fatal(err)
	}
	svc := service.New(repository.New(db), dir)
	ConfigureRuntime(svc)
	t.Cleanup(func() {
		ConfigureRuntime(nil)
		svc.Close()
		sqlDB, _ := db.DB()
		_ = sqlDB.Close()
	})
	router := gin.New()
	api := router.Group("/api")
	RegisterAdultContentRoutes(api, svc)
	RegisterPoseLibraryRoutes(api, svc)
	cookie := "pose-adult-session.pose-token"
	request := func(method, path, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		req.AddCookie(&http.Cookie{Name: service.SessionCookieName, Value: cookie})
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}
	decodePage := func(rec *httptest.ResponseRecorder) struct {
		Data struct {
			Poses []struct {
				Key string `json:"key"`
			} `json:"poses"`
			Total         int64 `json:"total"`
			AdultCount    int64 `json:"adultCount"`
			AdultUnlocked bool  `json:"adultUnlocked"`
		} `json:"data"`
	} {
		t.Helper()
		var page struct {
			Data struct {
				Poses []struct {
					Key string `json:"key"`
				} `json:"poses"`
				Total         int64 `json:"total"`
				AdultCount    int64 `json:"adultCount"`
				AdultUnlocked bool  `json:"adultUnlocked"`
			} `json:"data"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
			t.Fatal(err)
		}
		return page
	}
	locked := decodePage(request(http.MethodGet, "/api/pose-library/poses", ""))
	if locked.Data.Total != 1 || locked.Data.AdultCount != 1 || locked.Data.AdultUnlocked {
		t.Fatalf("locked catalog = %+v", locked.Data)
	}
	for _, pose := range locked.Data.Poses {
		if pose.Key == "adult" {
			t.Fatal("locked catalog exposed adult pose")
		}
	}
	if rec := request(http.MethodPost, "/api/pose-library/use", `{"ids":["pose-adult"]}`); rec.Code != http.StatusNotFound {
		t.Fatalf("locked adult use status = %d, body=%s", rec.Code, rec.Body.String())
	}
	if rec := request(http.MethodPost, "/api/adult-content/confirm", ""); rec.Code != http.StatusOK {
		t.Fatalf("confirm status = %d, body=%s", rec.Code, rec.Body.String())
	}
	unlocked := decodePage(request(http.MethodGet, "/api/pose-library/poses", ""))
	if unlocked.Data.Total != 2 || !unlocked.Data.AdultUnlocked {
		t.Fatalf("unlocked catalog = %+v", unlocked.Data)
	}
	found := false
	for _, pose := range unlocked.Data.Poses {
		if pose.Key == "adult" {
			found = true
		}
	}
	if !found {
		t.Fatal("unlocked catalog did not include adult pose")
	}
}
