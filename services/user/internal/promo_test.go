package internal

import (
	"context"
	"testing"
	"time"
)

func TestPromoExtendsExistingPremium(t *testing.T) {
	srv, app := setup(t)
	ctx := context.Background()
	pool := app.Store.Pool()
	user := "dddddddd-dddd-dddd-dddd-dddddddddddd"
	if err := app.Handle(ctx, mkEvent(t, "user.registered", map[string]any{
		"user_id": user, "email": "long@example.com", "display_name": "Long",
	})); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO promo_codes (code, duration_days, max_redemptions)
		VALUES ('TEST-SECOND', 30, 10) ON CONFLICT DO NOTHING`); err != nil {
		t.Fatal(err)
	}
	expiresAt := func() *time.Time {
		var e *time.Time
		if err := pool.QueryRow(ctx, `SELECT expires_at FROM entitlements WHERE user_id = $1`, user).Scan(&e); err != nil {
			t.Fatal(err)
		}
		return e
	}

	// Premium for another 100 days; a 30-day code makes it 130, not 30.
	until := time.Now().Add(100 * 24 * time.Hour)
	if _, err := pool.Exec(ctx, `UPDATE entitlements SET plan = 'premium', status = 'active', expires_at = $2
		WHERE user_id = $1`, user, until); err != nil {
		t.Fatal(err)
	}
	if resp, data := req(t, "POST", srv.URL+"/me/entitlement/redeem", map[string]string{"code": "TEST-PREMIUM"}, hdr(user, "USER")); resp.StatusCode != 200 {
		t.Fatalf("redeem: %d %s", resp.StatusCode, data)
	}
	if got, want := *expiresAt(), until.AddDate(0, 0, 30); got.Sub(want).Abs() > time.Minute {
		t.Fatalf("expires %v, want %v", got, want)
	}

	// Open-ended premium: the code is refused and not used up.
	if _, err := pool.Exec(ctx, `UPDATE entitlements SET expires_at = NULL WHERE user_id = $1`, user); err != nil {
		t.Fatal(err)
	}
	if resp, _ := req(t, "POST", srv.URL+"/me/entitlement/redeem", map[string]string{"code": "TEST-SECOND"}, hdr(user, "USER")); resp.StatusCode != 400 {
		t.Fatalf("open-ended premium: expected 400, got %d", resp.StatusCode)
	}
	if e := expiresAt(); e != nil {
		t.Fatalf("open-ended premium was cut to %v", e)
	}
	var used int
	_ = pool.QueryRow(ctx, `SELECT redeemed_count FROM promo_codes WHERE code = 'TEST-SECOND'`).Scan(&used)
	if used != 0 {
		t.Fatalf("refused code was counted as redeemed: %d", used)
	}
}
