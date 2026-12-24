package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestGetContactInfoWithEmptyAvatar проверяет, что пустой avatar не ломает разбор ответа:
// WhatsApp отдаёт пустую строку у контакта без фотографии, а телефон — строкой,
// которая у контакта с @lid остаётся пустой
func TestGetContactInfoWithEmptyAvatar(t *testing.T) {
	const responseBody = `{"avatar":"","name":"Иван","contactName":"Иван","email":"","category":"",` +
		`"description":"","products":[],"chatId":"273555208052811@lid","lastSeen":null,` +
		`"isArchive":false,"isDisappearing":false,"isMute":false,"messageExpiration":0,` +
		`"muteExpiration":null,"isBusiness":false,"phoneNumber":""}`

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if _, err := w.Write([]byte(responseBody)); err != nil {
			t.Errorf("запись ответа: %v", err)
		}
	}))
	defer server.Close()

	client, err := NewClient(server.URL, WithClient(server.Client()))
	if err != nil {
		t.Fatalf("создание клиента: %v", err)
	}

	params := WaInstanceIdInstanceGetContactInfoApiTokenInstancePostParams{
		IdInstance:       "1101000001",
		ApiTokenInstance: "token",
	}
	request := NewOptWaInstanceIdInstanceGetContactInfoApiTokenInstancePostReq(
		WaInstanceIdInstanceGetContactInfoApiTokenInstancePostReq{
			ChatId: "273555208052811@lid",
		},
	)

	ok, err := client.WaInstanceIdInstanceGetContactInfoApiTokenInstancePost(context.Background(), request, params)
	if err != nil {
		t.Fatalf("вызов GetContactInfo: %v", err)
	}

	phone, phoneSet := ok.PhoneNumber.Get()
	if !phoneSet || phone != "" {
		t.Fatalf("телефон не разобран: значение %q, установлено %t", phone, phoneSet)
	}
	if ok.ChatId != "273555208052811@lid" {
		t.Fatalf("chatId не разобран: %q", ok.ChatId)
	}
	if ok.Avatar != "" {
		t.Fatalf("avatar должен остаться пустым: %q", ok.Avatar)
	}
}
