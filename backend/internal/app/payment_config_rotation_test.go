package app

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"
	"time"

	"yingce/backend/internal/model"
	"yingce/backend/internal/payment"
)

type paymentConfigRotationProvider struct {
	calls []string
}

func (p *paymentConfigRotationProvider) Descriptor() payment.Descriptor {
	return payment.Descriptor{
		ID: PaymentProviderAlipay, PluginID: PaymentPluginAlipayPage, PluginVersion: "1.0.0",
		Name: "Alipay rotation test", CheckoutMode: "redirect", IdentityFields: []string{"appId", "sellerId"},
	}
}

func (p *paymentConfigRotationProvider) ValidateConfig(payment.Config) error { return nil }

func (p *paymentConfigRotationProvider) CreateOrder(context.Context, payment.Config, payment.CreateRequest) (payment.Checkout, error) {
	return payment.Checkout{Mode: "redirect", Value: "https://example.invalid"}, nil
}

func (p *paymentConfigRotationProvider) QueryOrder(_ context.Context, config payment.Config, _ payment.QueryRequest) (payment.Result, error) {
	p.calls = append(p.calls, config["privateKey"])
	if config["privateKey"] == "old" {
		return payment.Result{}, &payment.ProviderError{Code: "isv.invalid-signature"}
	}
	return payment.Result{}, payment.ErrOrderNotFound
}

func (p *paymentConfigRotationProvider) CloseOrder(context.Context, payment.Config, payment.CloseRequest) (payment.Result, error) {
	return payment.Result{}, payment.ErrOrderNotFound
}

func (p *paymentConfigRotationProvider) VerifyNotification(context.Context, payment.Config, http.Header, []byte) (payment.Notification, error) {
	return payment.Notification{}, errors.New("not used")
}

func (p *paymentConfigRotationProvider) DownloadTradeBill(context.Context, payment.Config, time.Time) ([]payment.BillRecord, error) {
	return nil, errors.New("not used")
}

func setupPaymentConfigRotationTest(t *testing.T) (*Service, *model.PaymentOrder, *paymentConfigRotationProvider) {
	t.Helper()
	s, db, _, _ := creationTestService(t)
	provider := &paymentConfigRotationProvider{}
	registry, err := payment.NewRegistry(provider)
	if err != nil {
		t.Fatal(err)
	}
	s.paymentRegistry = registry
	addConfig := func(id, privateKey, sellerID string) *model.PaymentProviderConfig {
		raw, err := json.Marshal(payment.Config{"appId": "app-1", "sellerId": sellerID, "privateKey": privateKey})
		if err != nil {
			t.Fatal(err)
		}
		cipher, err := s.encryptSettingSecret(string(raw))
		if err != nil {
			t.Fatal(err)
		}
		config := &model.PaymentProviderConfig{
			ID: id, ProviderID: PaymentProviderAlipay, PluginID: PaymentPluginAlipayPage, PluginVersion: "1.0.0",
			Enabled: true, CloseAfterMinutes: 30, ConfigCipher: cipher,
		}
		if err := s.repo.CreatePaymentProviderConfig(config); err != nil {
			t.Fatal(err)
		}
		return config
	}
	oldConfig := addConfig("config-old", "old", "seller-1")
	addConfig("config-new", "new", "seller-1")
	order := &model.PaymentOrder{
		ID: "order-rotation", UserID: "user", IdempotencyKey: "rotation-key", MerchantOrderNo: "merchant-rotation",
		ProviderID: PaymentProviderAlipay, PluginID: PaymentPluginAlipayPage, PluginVersion: "1.0.0",
		ProviderConfigID: oldConfig.ID, ProviderConfigVersion: oldConfig.Version,
		AmountFen: 100, ChargeAmountFen: 100, Currency: "CNY", ChargeCurrency: "CNY",
		Status: model.PaymentOrderPending, ExpiresAt: time.Now().Add(time.Hour),
	}
	if err := db.Create(order).Error; err != nil {
		t.Fatal(err)
	}
	return s, order, provider
}

func TestPaymentQueryFallsBackToLatestCompatibleConfig(t *testing.T) {
	s, order, provider := setupPaymentConfigRotationTest(t)
	if err := s.queryPaymentOrder(t.Context(), order); err != nil {
		t.Fatal(err)
	}
	if len(provider.calls) != 2 || provider.calls[0] != "old" || provider.calls[1] != "new" {
		t.Fatalf("query config attempts = %#v", provider.calls)
	}
	stored, err := s.repo.PaymentOrder(order.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Status != model.PaymentOrderPending || stored.ProviderStatus != "NOT_FOUND" {
		t.Fatalf("order after rotated query = %+v", stored)
	}
}

func TestExpiredPaymentOrderClosesAfterConfigRotation(t *testing.T) {
	s, order, provider := setupPaymentConfigRotationTest(t)
	order.ExpiresAt = time.Now().Add(-time.Minute)
	if err := s.closePaymentOrder(t.Context(), order); err != nil {
		t.Fatal(err)
	}
	if len(provider.calls) != 3 || provider.calls[0] != "old" || provider.calls[1] != "new" || provider.calls[2] != "new" {
		t.Fatalf("close config attempts = %#v", provider.calls)
	}
	stored, err := s.repo.PaymentOrder(order.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Status != model.PaymentOrderClosed || stored.ProviderStatus != "NOT_FOUND" {
		t.Fatalf("order after rotated close = %+v", stored)
	}
}

func TestPaymentQueryRejectsFallbackWhenMerchantIdentityChanges(t *testing.T) {
	s, order, provider := setupPaymentConfigRotationTest(t)
	raw, err := json.Marshal(payment.Config{"appId": "app-1", "sellerId": "seller-2", "privateKey": "new"})
	if err != nil {
		t.Fatal(err)
	}
	cipher, err := s.encryptSettingSecret(string(raw))
	if err != nil {
		t.Fatal(err)
	}
	if err := s.repo.CreatePaymentProviderConfig(&model.PaymentProviderConfig{
		ID: "config-other-seller", ProviderID: PaymentProviderAlipay, PluginID: PaymentPluginAlipayPage, PluginVersion: "1.0.0",
		Enabled: true, CloseAfterMinutes: 30, ConfigCipher: cipher,
	}); err != nil {
		t.Fatal(err)
	}
	if err := s.queryPaymentOrder(t.Context(), order); err == nil {
		t.Fatal("cross-merchant fallback should be rejected")
	}
	if len(provider.calls) != 1 || provider.calls[0] != "old" {
		t.Fatalf("query config attempts = %#v", provider.calls)
	}
}
