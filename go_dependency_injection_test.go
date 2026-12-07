package belajar_go_dependency_injection

import (
	"fmt"
	"testing"
)

// --- Komponen In-Memory (Tanpa DB / Koneksi Eksternal) ---

type Clock struct {
	now string
}

func NewClock(now string) *Clock {
	return &Clock{now: now}
}

type AuditLog struct {
	clock   *Clock
	entries []string
}

func NewAuditLog(clock *Clock) *AuditLog {
	return &AuditLog{
		clock:   clock,
		entries: make([]string, 0),
	}
}

func (a *AuditLog) Record(event string) {
	a.entries = append(a.entries, fmt.Sprintf("[%s] %s", a.clock.now, event))
}

type WalletRepo struct {
	clock *Clock
	audit *AuditLog
	saldo map[string]int
}

func NewWalletRepo(clock *Clock, audit *AuditLog) *WalletRepo {
	return &WalletRepo{
		clock: clock,
		audit: audit,
		saldo: map[string]int{"budi": 100000},
	}
}

type PromoRule struct {
	clock *Clock
	audit *AuditLog
}

func NewPromoRule(clock *Clock, audit *AuditLog) *PromoRule {
	return &PromoRule{
		clock: clock,
		audit: audit,
	}
}

type PaymentService struct {
	clock *Clock
	audit *AuditLog
	repo  *WalletRepo
	promo *PromoRule
}

func NewPaymentService(clock *Clock, audit *AuditLog, repo *WalletRepo, promo *PromoRule) *PaymentService {
	return &PaymentService{
		clock: clock,
		audit: audit,
		repo:  repo,
		promo: promo,
	}
}

type CheckoutUseCase struct {
	clock   *Clock
	audit   *AuditLog
	payment *PaymentService
}

func NewCheckoutUseCase(clock *Clock, audit *AuditLog, payment *PaymentService) *CheckoutUseCase {
	return &CheckoutUseCase{
		clock:   clock,
		audit:   audit,
		payment: payment,
	}
}

type OrderController struct {
	clock    *Clock
	audit    *AuditLog
	checkout *CheckoutUseCase
}

func NewOrderController(clock *Clock, audit *AuditLog, checkout *CheckoutUseCase) *OrderController {
	return &OrderController{
		clock:    clock,
		audit:    audit,
		checkout: checkout,
	}
}

// Manual Dependency Injection
// Walau terlihat oke oke saja, namun jujur saja sedikit ribet hanya untuk membuat sesuatu kita perlu berkali kali membuat sesuatu  pdhal pada akhirnya yang kita butuhkan adalah appnya

func TestManualDependencyInjection(t *testing.T) {
	// Harus rakit dari bawah ke atas, sambil mengoper clock & audit berulang kali:
	clock := NewClock("2026-12-07 09:00")
	audit := NewAuditLog(clock)

	repo := NewWalletRepo(clock, audit)
	promo := NewPromoRule(clock, audit)

	payment := NewPaymentService(clock, audit, repo, promo)
	checkout := NewCheckoutUseCase(clock, audit, payment)
	controller := NewOrderController(clock, audit, checkout)

	if controller == nil || controller.checkout == nil {
		t.Fatal("gagal merakit dependency")
	}

	audit.Record("test selesai")
	if len(audit.entries) != 1 {
		t.Fatalf("expected 1 audit entry, got %d", len(audit.entries))
	}
}

// Provider & Injector
// Pergi ke file simple.go dalam folder simple
// Disana akan ada penjelasan lengkap tentang Provider dan Injector
// Disini akan langsung mengskip materi sampai ke bagaimana implementasi dari Provider dan Injector
