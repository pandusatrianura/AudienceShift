package inspector_test

import (
	"testing"
	"time"

	"github.com/pandusatrianura/AudienceShift/internal/features/inspector"
)

func TestGitHubSignature(t *testing.T) {
	payload := []byte(`{"action":"opened","issue":{"number":1}}`)
	secret := "my_github_secret"

	sig := inspector.GenerateGitHubSignature(payload, secret)

	if !inspector.VerifyGitHubSignature(payload, sig, secret) {
		t.Errorf("GitHub signature verification failed")
	}

	// Tampered payload
	tampered := []byte(`{"action":"closed","issue":{"number":1}}`)
	if inspector.VerifyGitHubSignature(tampered, sig, secret) {
		t.Errorf("expected tampered payload to fail verification")
	}

	// Wrong secret
	if inspector.VerifyGitHubSignature(payload, sig, "wrong_secret") {
		t.Errorf("expected wrong secret to fail verification")
	}
}

func TestStripeSignature(t *testing.T) {
	payload := []byte(`{"type":"payment_intent.succeeded","amount":2000}`)
	secret := "whsec_test_secret_stripe"
	now := time.Now()

	sig := inspector.GenerateStripeSignature(payload, secret, now)

	// Valid with 5 minutes tolerance
	if !inspector.VerifyStripeSignature(payload, sig, secret, 5*time.Minute) {
		t.Errorf("Stripe signature verification failed")
	}

	// Tampered payload
	tampered := []byte(`{"type":"payment_intent.succeeded","amount":999999}`)
	if inspector.VerifyStripeSignature(tampered, sig, secret, 5*time.Minute) {
		t.Errorf("expected tampered Stripe payload to fail verification")
	}

	// Expired tolerance
	oldTime := now.Add(-10 * time.Minute)
	oldSig := inspector.GenerateStripeSignature(payload, secret, oldTime)
	if inspector.VerifyStripeSignature(payload, oldSig, secret, 1*time.Minute) {
		t.Errorf("expected expired Stripe signature to fail tolerance check")
	}
}

func TestSlackSignature(t *testing.T) {
	payload := []byte(`command=/echo&text=hello`)
	secret := "slack_signing_secret_123"
	now := time.Now()

	sig, ts := inspector.GenerateSlackSignature(payload, secret, now)

	if !inspector.VerifySlackSignature(payload, sig, ts, secret, 5*time.Minute) {
		t.Errorf("Slack signature verification failed")
	}

	// Tampered payload
	if inspector.VerifySlackSignature([]byte("tampered"), sig, ts, secret, 5*time.Minute) {
		t.Errorf("expected tampered Slack payload to fail verification")
	}
}

func TestMidtransSignature(t *testing.T) {
	orderID := "order-101"
	statusCode := "200"
	grossAmount := "150000.00"
	serverKey := "SB-Mid-server-key-xyz"

	sig := inspector.GenerateMidtransSignature(orderID, statusCode, grossAmount, serverKey)

	if !inspector.VerifyMidtransSignature(orderID, statusCode, grossAmount, serverKey, sig) {
		t.Errorf("Midtrans signature verification failed")
	}

	// Invalid order
	if inspector.VerifyMidtransSignature("order-999", statusCode, grossAmount, serverKey, sig) {
		t.Errorf("expected wrong order ID to fail Midtrans verification")
	}
}

func TestResignWebhook(t *testing.T) {
	// Stripe resigning
	stripeReq := &inspector.HTTPRequest{
		Headers: map[string][]string{
			"Stripe-Signature": {"old_sig"},
		},
		Body: []byte(`{"event":"checkout.session.completed"}`),
	}
	secret := "whsec_stripe_test"

	if err := inspector.ResignWebhook(stripeReq, secret); err != nil {
		t.Fatalf("ResignWebhook failed: %v", err)
	}

	newSig := stripeReq.Header("Stripe-Signature")
	if newSig == "old_sig" || newSig == "" {
		t.Fatalf("expected updated Stripe-Signature, got %q", newSig)
	}

	if !inspector.VerifyStripeSignature(stripeReq.Body, newSig, secret, 1*time.Minute) {
		t.Fatalf("re-signed Stripe signature could not be verified")
	}

	// GitHub resigning
	ghReq := &inspector.HTTPRequest{
		Headers: map[string][]string{
			"X-Hub-Signature-256": {"old_gh_sig"},
		},
		Body: []byte(`{"action":"created"}`),
	}
	ghSecret := "gh_secret_test"
	if err := inspector.ResignWebhook(ghReq, ghSecret); err != nil {
		t.Fatalf("ResignWebhook GitHub failed: %v", err)
	}
	newGHSig := ghReq.Header("X-Hub-Signature-256")
	if !inspector.VerifyGitHubSignature(ghReq.Body, newGHSig, ghSecret) {
		t.Fatalf("re-signed GitHub signature could not be verified")
	}

	// LemonSqueezy resigning
	lsReq := &inspector.HTTPRequest{
		Headers: map[string][]string{
			"X-Signature": {"old_ls_sig"},
		},
		Body: []byte(`{"event_name":"order_created","data":{"id":"101"}}`),
	}
	lsSecret := "ls_secret_test"
	if err := inspector.ResignWebhook(lsReq, lsSecret); err != nil {
		t.Fatalf("ResignWebhook LemonSqueezy failed: %v", err)
	}
	newLSSig := lsReq.Header("X-Signature")
	if !inspector.VerifyLemonSqueezySignature(lsReq.Body, newLSSig, lsSecret) {
		t.Fatalf("re-signed LemonSqueezy signature could not be verified")
	}

	// Paddle resigning
	paddleReq := &inspector.HTTPRequest{
		Headers: map[string][]string{
			"Paddle-Signature": {"ts=100;h1=old"},
		},
		Body: []byte(`{"event_type":"subscription.created"}`),
	}
	paddleSecret := "paddle_secret_test"
	if err := inspector.ResignWebhook(paddleReq, paddleSecret); err != nil {
		t.Fatalf("ResignWebhook Paddle failed: %v", err)
	}
	newPaddleSig := paddleReq.Header("Paddle-Signature")
	if !inspector.VerifyPaddleSignature(paddleReq.Body, newPaddleSig, paddleSecret, 1*time.Minute) {
		t.Fatalf("re-signed Paddle signature could not be verified")
	}

	// Razorpay resigning
	rzpReq := &inspector.HTTPRequest{
		Headers: map[string][]string{
			"X-Razorpay-Signature": {"old_rzp_sig"},
		},
		Body: []byte(`{"event":"payment.captured"}`),
	}
	rzpSecret := "rzp_secret_test"
	if err := inspector.ResignWebhook(rzpReq, rzpSecret); err != nil {
		t.Fatalf("ResignWebhook Razorpay failed: %v", err)
	}
	newRZPSig := rzpReq.Header("X-Razorpay-Signature")
	if !inspector.VerifyRazorpaySignature(rzpReq.Body, newRZPSig, rzpSecret) {
		t.Fatalf("re-signed Razorpay signature could not be verified")
	}
}

func TestLemonSqueezySignature(t *testing.T) {
	payload := []byte(`{"event_name":"order_created","data":{"id":"1"}}`)
	secret := "test_lemon_secret"

	sig := inspector.GenerateLemonSqueezySignature(payload, secret)

	if !inspector.VerifyLemonSqueezySignature(payload, sig, secret) {
		t.Errorf("LemonSqueezy signature verification failed")
	}

	// Tampered payload
	tampered := []byte(`{"event_name":"order_created","data":{"id":"2"}}`)
	if inspector.VerifyLemonSqueezySignature(tampered, sig, secret) {
		t.Errorf("expected tampered LemonSqueezy payload to fail verification")
	}

	// Wrong secret
	if inspector.VerifyLemonSqueezySignature(payload, sig, "wrong_secret") {
		t.Errorf("expected wrong secret to fail verification")
	}
}

func TestPaddleSignature(t *testing.T) {
	payload := []byte(`{"event_type":"subscription.created"}`)
	secret := "test_paddle_secret"
	now := time.Now()

	sig := inspector.GeneratePaddleSignature(payload, secret, now)

	// Valid with 5 minutes tolerance
	if !inspector.VerifyPaddleSignature(payload, sig, secret, 5*time.Minute) {
		t.Errorf("Paddle signature verification failed")
	}

	// Tampered payload
	tampered := []byte(`{"event_type":"subscription.deleted"}`)
	if inspector.VerifyPaddleSignature(tampered, sig, secret, 5*time.Minute) {
		t.Errorf("expected tampered Paddle payload to fail verification")
	}

	// Expired tolerance
	oldTime := now.Add(-10 * time.Minute)
	oldSig := inspector.GeneratePaddleSignature(payload, secret, oldTime)
	if inspector.VerifyPaddleSignature(payload, oldSig, secret, 1*time.Minute) {
		t.Errorf("expected expired Paddle signature to fail tolerance check")
	}
}

func TestRazorpaySignature(t *testing.T) {
	payload := []byte(`{"event":"payment.captured","amount":5000}`)
	secret := "test_razorpay_secret"

	sig := inspector.GenerateRazorpaySignature(payload, secret)

	if !inspector.VerifyRazorpaySignature(payload, sig, secret) {
		t.Errorf("Razorpay signature verification failed")
	}

	// Tampered payload
	tampered := []byte(`{"event":"payment.captured","amount":9999}`)
	if inspector.VerifyRazorpaySignature(tampered, sig, secret) {
		t.Errorf("expected tampered Razorpay payload to fail verification")
	}

	// Wrong secret
	if inspector.VerifyRazorpaySignature(payload, sig, "wrong_secret") {
		t.Errorf("expected wrong secret to fail verification")
	}
}
