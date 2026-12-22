package repository

import (
	"testing"

	"yingce/backend/internal/model"
)

func TestRefundBillingOrderReturnsReferenceImageFeeReservation(t *testing.T) {
	repo := setupBillingPoolTestRepo(t)
	const userID = "reference-image-user"
	if err := repo.db.Create(&model.User{ID: userID, Username: userID, Role: model.UserRoleUser, Status: model.UserStatusActive}).Error; err != nil {
		t.Fatal(err)
	}
	if err := repo.db.Create(&model.CreditAccount{UserID: userID, AvailableMicrocredits: 100_000_000}).Error; err != nil {
		t.Fatal(err)
	}
	order := &model.BillingOrder{
		ID: "reference-image-order", UserID: userID, IdempotencyKey: "reference-image-order",
		Capability: "video", BillingMode: "per_second", Quantity: 5,
		UnitPriceMicrocredits: 1_000_000, AmountMicrocredits: 27_000_000, ReservedAmountMicrocredits: 27_000_000,
		ReferenceImageCount: 2, ReferenceImageUnitPriceMicrocredits: 11_000_000,
		Status: model.BillingStatusReserved,
	}
	if err := repo.ReserveBillingOrder(order); err != nil {
		t.Fatalf("ReserveBillingOrder() error = %v", err)
	}
	account, err := repo.CreditAccount(userID)
	if err != nil {
		t.Fatal(err)
	}
	if account.AvailableMicrocredits != 73_000_000 || account.ReservedMicrocredits != 27_000_000 {
		t.Fatalf("account after reserve = %#v", account)
	}
	if err := repo.RefundBillingOrder(order.ID, "上游生成失败"); err != nil {
		t.Fatalf("RefundBillingOrder() error = %v", err)
	}
	account, err = repo.CreditAccount(userID)
	if err != nil {
		t.Fatal(err)
	}
	if account.AvailableMicrocredits != 100_000_000 || account.ReservedMicrocredits != 0 {
		t.Fatalf("account after full refund = %#v", account)
	}
}
