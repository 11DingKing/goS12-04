package service

import (
	"testing"
	"time"

	"batteryops/internal/domain"
)

// TestNotificationAuditSurvivesWallBoardView describes the expected public
// behaviour of the notification log.
//
// Input: a maintenance order is auto-transferred to the backup engineer, which
// pages both engineers by SMS.  The duty-room wall board is then rendered via
// the masked notification history, and afterwards an audit lookup asks which
// notifications each engineer received.
//
// Expected output: the wall board shows masked recipients, while the audit
// lookup and the raw notification log keep returning the real recipient
// identifiers, both before and after the wall board is rendered.  Rendering the
// wall board twice must produce the same masked output.
func TestNotificationAuditSurvivesWallBoardView(t *testing.T) {
	svc, _, notifier := newTestService(30 * time.Millisecond)
	registerCabin(svc, "cabin-notify-1")

	result, err := svc.ReportAlarm("cabin-notify-1", domain.AlarmTempOverLimit, "inspector-1")
	if err != nil {
		t.Fatalf("report alarm: %v", err)
	}
	if _, err := svc.DispatchMaintenance(result.Order.ID, "dispatcher-1", "engineer-101", "engineer-202"); err != nil {
		t.Fatalf("dispatch: %v", err)
	}

	time.Sleep(80 * time.Millisecond)
	if transferred := svc.CheckOverdueTransfers(); len(transferred) != 1 {
		t.Fatalf("expected 1 auto-transferred order, got %d", len(transferred))
	}

	if got := len(notifier.Messages()); got != 2 {
		t.Fatalf("expected 2 notifications, got %d", got)
	}
	if got := len(svc.NotificationsFor("engineer-101")); got != 1 {
		t.Fatalf("before rendering the wall board: expected 1 notification for engineer-101, got %d", got)
	}
	if got := len(svc.NotificationsFor("engineer-202")); got != 1 {
		t.Fatalf("before rendering the wall board: expected 1 notification for engineer-202, got %d", got)
	}

	// Render the duty-room wall board.
	board := svc.NotificationHistory()
	if len(board) != 2 {
		t.Fatalf("expected 2 wall-board entries, got %d", len(board))
	}
	for _, m := range board {
		if m.To != "eng*********" {
			t.Fatalf("expected masked recipient eng*********, got %q", m.To)
		}
	}

	// Rendering the wall board must not change the stored log.
	raw := notifier.Messages()
	if len(raw) != 2 {
		t.Fatalf("expected 2 stored notifications, got %d", len(raw))
	}
	recipients := map[string]int{}
	for _, m := range raw {
		recipients[m.To]++
	}
	if recipients["engineer-101"] != 1 || recipients["engineer-202"] != 1 {
		t.Fatalf("stored notification log must keep the real recipients, got %v", recipients)
	}

	// The audit lookup must still find the engineers after the wall board was
	// rendered.
	if got := len(svc.NotificationsFor("engineer-101")); got != 1 {
		t.Fatalf("after rendering the wall board: expected 1 notification for engineer-101, got %d", got)
	}
	if got := len(svc.NotificationsFor("engineer-202")); got != 1 {
		t.Fatalf("after rendering the wall board: expected 1 notification for engineer-202, got %d", got)
	}

	// Rendering the wall board again must be stable.
	board2 := svc.NotificationHistory()
	if len(board2) != len(board) {
		t.Fatalf("expected a stable wall board size, got %d then %d", len(board), len(board2))
	}
	for i := range board2 {
		if board2[i].To != board[i].To {
			t.Fatalf("wall board entry %d changed between renders: %q then %q", i, board[i].To, board2[i].To)
		}
		if board2[i].Body != board[i].Body {
			t.Fatalf("wall board body %d changed between renders", i)
		}
	}
}

// TestInventoryNotificationAuditLookup covers the same audit lookup on the
// inventory notification path.
func TestInventoryNotificationAuditLookup(t *testing.T) {
	svc, _, _ := newTestService(30 * time.Minute)
	if _, err := svc.AddSparePart("part-fuse", "DC Fuse", "pcs", 4, 6); err != nil {
		t.Fatalf("add part: %v", err)
	}
	if _, _, err := svc.ConsumePart("part-fuse", 1); err != nil {
		t.Fatalf("consume: %v", err)
	}

	if got := len(svc.NotificationsFor("inventory")); got != 1 {
		t.Fatalf("expected 1 inventory notification, got %d", got)
	}

	_ = svc.NotificationHistory()

	if got := len(svc.NotificationsFor("inventory")); got != 1 {
		t.Fatalf("after rendering the wall board: expected 1 inventory notification, got %d", got)
	}
}
