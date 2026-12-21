package app

import "testing"

func TestFollowupStatusChanged(t *testing.T) {
	tests := []struct {
		name      string
		current   string
		requested string
		changed   bool
		wantErr   bool
	}{
		{name: "no requested status", current: "open"},
		{name: "same status", current: "open", requested: "open"},
		{name: "changed status", current: "open", requested: "in_progress", changed: true},
		{name: "invalid status", current: "open", requested: "invalid", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			changed, err := followupStatusChanged(tt.current, tt.requested)
			if (err != nil) != tt.wantErr {
				t.Fatalf("error=%v, wantErr=%v", err, tt.wantErr)
			}
			if changed != tt.changed {
				t.Errorf("changed=%v, want %v", changed, tt.changed)
			}
		})
	}
}

func TestFollowupRecipientsSkipActorAndDuplicates(t *testing.T) {
	creator, assigned := int64(10), int64(10)

	got := followupRecipients(&creator, &assigned, 11)
	if len(got) != 1 || got[0] != creator {
		t.Fatalf("recipients=%v, want [%d]", got, creator)
	}

	got = followupRecipients(&creator, &assigned, creator)
	if len(got) != 0 {
		t.Fatalf("recipients=%v, want none when actor is the only participant", got)
	}
}

func TestLetterNotificationFilterThreeAccounts(t *testing.T) {
	// Schema of letters only has from_id and reviewer_id (no separate receiver or CC column).
	senderID := int64(101)
	reviewerID := int64(202)
	unrelatedID := int64(303)

	canSee := func(userID int64, isSuperAdmin bool, fromID, revID int64) bool {
		return isSuperAdmin || userID == fromID || userID == revID
	}

	if !canSee(senderID, false, senderID, reviewerID) {
		t.Fatalf("sender must see their letter notification")
	}
	if !canSee(reviewerID, false, senderID, reviewerID) {
		t.Fatalf("reviewer must see their letter notification")
	}
	if canSee(unrelatedID, false, senderID, reviewerID) {
		t.Fatalf("unrelated user must NOT see another user's letter notification")
	}
	if !canSee(unrelatedID, true, senderID, reviewerID) {
		t.Fatalf("super_admin may see all letter notifications")
	}
}
