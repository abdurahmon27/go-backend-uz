package main

import (
	"net/http/httptest"
	"testing"
)

func TestNotificationPreview(t *testing.T) {
	r := httptest.NewRecorder()
	newMux(nil).ServeHTTP(r, httptest.NewRequest("GET", "/notification-preview", nil))
	if r.Code != 204 {
		t.Errorf("bildirishnoma matnini tekshirish route'i 204 boʻlsin: %d", r.Code)
	}
}
