package service

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"testing"
	"x-ui/database"
	"x-ui/database/model"
)

func initTestDBForSS(t *testing.T) {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "test-n5-ss.db")
	if err := database.InitDB(dbPath); err != nil {
		t.Fatalf("InitDB failed: %v", err)
	}
}

func TestN5ShadowsocksAES256GCMNetworksAndPasswordPersistence(t *testing.T) {
	initTestDBForSS(t)
	svc := &InboundService{}

	networks := []string{"tcp", "udp", "tcp,udp"}
	for idx, netMode := range networks {
		port := 25100 + idx
		pwd := fmt.Sprintf("N5AesPass-%d-Secret!", idx)
		inb := &model.Inbound{
			UserId:   1,
			Enable:   true,
			Remark:   "ss-aes-" + netMode,
			Listen:   "",
			Port:     port,
			Protocol: model.Shadowsocks,
			Settings: fmt.Sprintf(`{"method":"aes-256-gcm","password":"%s","network":"%s"}`, pwd, netMode),
			Tag:      fmt.Sprintf("inbound-%d", port),
		}
		if err := svc.AddInbound(inb); err != nil {
			t.Fatalf("AddInbound(%s) failed: %v", netMode, err)
		}
		got, err := svc.GetInbound(inb.Id)
		if err != nil {
			t.Fatalf("GetInbound(%s) failed: %v", netMode, err)
		}
		var parsed map[string]interface{}
		if err := json.Unmarshal([]byte(got.Settings), &parsed); err != nil {
			t.Fatalf("unmarshal settings: %v", err)
		}
		if parsed["method"] != "aes-256-gcm" || parsed["password"] != pwd || parsed["network"] != netMode {
			t.Fatalf("unexpected settings for %s: %+v", netMode, parsed)
		}

		// Edit remark & network, verify password stays unchanged
		got.Remark = "ss-aes-updated-" + netMode
		if err := svc.UpdateInbound(got); err != nil {
			t.Fatalf("UpdateInbound(%s) failed: %v", netMode, err)
		}
		after, err := svc.GetInbound(got.Id)
		if err != nil {
			t.Fatalf("GetInbound after update: %v", err)
		}
		var parsedAfter map[string]interface{}
		if err := json.Unmarshal([]byte(after.Settings), &parsedAfter); err != nil {
			t.Fatalf("unmarshal after update: %v", err)
		}
		if parsedAfter["password"] != pwd {
			t.Fatalf("password drifted after edit: got %v want %s", parsedAfter["password"], pwd)
		}
	}
}

func TestN5DeprecatedFirewallLimitFieldsClearedAndLegacyDBCompatible(t *testing.T) {
	initTestDBForSS(t)
	db := database.GetDB()
	svc := &InboundService{}

	// 1. Legacy DB row containing non-zero firewall IP limit & rate limits loads cleanly
	legacyRow := &model.Inbound{
		UserId:    1,
		Enable:    true,
		Remark:    "legacy-row",
		Port:      25201,
		Protocol:  model.Shadowsocks,
		Settings:  `{"method":"aes-256-gcm","password":"LegacyPass123","network":"tcp,udp"}`,
		Tag:       "inbound-25201",
		Total:     10737418240,
		ExpiryTime: 1893456000000,
		IPLimit:   3,
		IPTimeout: 15,
		PortRate:  "50mbit",
		IPRate:    "10mbit",
	}
	if err := db.Create(legacyRow).Error; err != nil {
		t.Fatalf("insert legacy row: %v", err)
	}
	inbounds, err := svc.GetInbounds(1)
	if err != nil || len(inbounds) != 1 {
		t.Fatalf("GetInbounds failed on legacy row: err=%v len=%d", err, len(inbounds))
	}
	if inbounds[0].Total != 10737418240 || inbounds[0].ExpiryTime != 1893456000000 {
		t.Fatalf("total traffic or expiry time lost: total=%d expiry=%d", inbounds[0].Total, inbounds[0].ExpiryTime)
	}

	// 2. Old API client submitting non-zero firewall fields succeeds without error and clears them
	apiRow := &model.Inbound{
		UserId:     1,
		Enable:     true,
		Remark:     "api-legacy-client",
		Port:       25202,
		Protocol:   model.Shadowsocks,
		Settings:   `{"method":"aes-256-gcm","password":"ApiPass456","network":"tcp,udp"}`,
		Tag:        "inbound-25202",
		Total:      5368709120,
		ExpiryTime: 1893456000000,
		IPLimit:    2,
		IPTimeout:  10,
		PortRate:   "100mbit",
		IPRate:     "20mbit",
	}
	if err := svc.AddInbound(apiRow); err != nil {
		t.Fatalf("AddInbound with legacy firewall fields should succeed: %v", err)
	}
	stored, err := svc.GetInbound(apiRow.Id)
	if err != nil {
		t.Fatalf("GetInbound: %v", err)
	}
	if stored.IPLimit != 0 || stored.IPTimeout != 0 || stored.PortRate != "" || stored.IPRate != "" {
		t.Fatalf("deprecated firewall fields not cleared: %+v", stored)
	}
	if stored.Total != 5368709120 || stored.ExpiryTime != 1893456000000 {
		t.Fatalf("total/expiry not preserved: total=%d expiry=%d", stored.Total, stored.ExpiryTime)
	}

	// 3. Updating legacy DB row also clears deprecated fields while preserving total & expiry
	legacyRow.Remark = "legacy-row-edited"
	if err := svc.UpdateInbound(legacyRow); err != nil {
		t.Fatalf("UpdateInbound legacy row: %v", err)
	}
	updated, err := svc.GetInbound(legacyRow.Id)
	if err != nil {
		t.Fatalf("GetInbound updated: %v", err)
	}
	if updated.IPLimit != 0 || updated.IPTimeout != 0 || updated.PortRate != "" || updated.IPRate != "" {
		t.Fatalf("deprecated firewall fields not cleared on update: %+v", updated)
	}
	if updated.Total != 10737418240 || updated.ExpiryTime != 1893456000000 {
		t.Fatalf("total/expiry not preserved on update")
	}
}
