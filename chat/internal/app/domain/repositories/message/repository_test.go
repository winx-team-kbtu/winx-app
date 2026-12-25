package message

import (
	"context"
	"fmt"
	"slices"
	"testing"

	dto "winx-chat/internal/app/domain/core/dto/repositories/message"
	"winx-chat/internal/app/models/models"
	"winx-chat/internal/app/testhelpers"
)

func TestListByChatIDReturnsNewestMessagesInOrder(t *testing.T) {
	db := testhelpers.SetupTestDB(t)
	if err := db.AutoMigrate(&models.Message{}); err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 7; i++ {
		if err := db.Create(&models.Message{ChatID: 1, SenderID: 10, Content: fmt.Sprintf("m%d", i)}).Error; err != nil {
			t.Fatal(err)
		}
	}
	if err := db.Create(&models.Message{ChatID: 2, SenderID: 10, Content: "other chat"}).Error; err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name          string
		limit, offset int
		want          []string
	}{
		{"latest page", 3, 0, []string{"m5", "m6", "m7"}},
		{"previous page", 3, 3, []string{"m2", "m3", "m4"}},
		{"last partial page", 3, 6, []string{"m1"}},
		{"short chat", 50, 0, []string{"m1", "m2", "m3", "m4", "m5", "m6", "m7"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			messages, err := NewRepository(db).ListByChatID(context.Background(), dto.ListDTO{ChatID: 1, Limit: tt.limit, Offset: tt.offset})
			if err != nil {
				t.Fatal(err)
			}
			got := make([]string, 0, len(messages))
			for _, m := range messages {
				got = append(got, m.Content)
			}
			if !slices.Equal(got, tt.want) {
				t.Fatalf("messages = %v, want %v", got, tt.want)
			}
		})
	}
}
