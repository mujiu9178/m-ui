package database

import (
	"path/filepath"
	"testing"
	"x-ui/database/model"
)

func TestSQLitePersistsInbound(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "nested", "panel.db")
	if err := InitDB(dbPath); err != nil {
		t.Fatal(err)
	}
	want := model.Inbound{Port: 23456, Protocol: model.AnyTLS, Tag: "test", Settings: `{}`}
	if err := GetDB().Create(&want).Error; err != nil {
		t.Fatal(err)
	}
	sqlDB, err := GetDB().DB()
	if err != nil {
		t.Fatal(err)
	}
	if err = sqlDB.Close(); err != nil {
		t.Fatal(err)
	}
	if err = InitDB(dbPath); err != nil {
		t.Fatal(err)
	}
	var got model.Inbound
	if err = GetDB().First(&got, want.Id).Error; err != nil {
		t.Fatal(err)
	}
	if got.Tag != want.Tag || got.Port != want.Port {
		t.Fatalf("incorrect persisted record: %+v", got)
	}
}
